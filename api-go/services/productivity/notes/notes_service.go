package notes

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotesService interface {
	ListFolderTree() ([]NoteFolderTreeResponse, error)
	CreateFolder(req *CreateFolderRequest) (*NoteFolderTreeResponse, error)
	UpdateFolder(id uint, req *UpdateFolderRequest) (*NoteFolderTreeResponse, error)
	DeleteFolder(id uint) error
	CreateNote(req *CreateNoteRequest) (*NoteResponse, error)
	UpdateNote(id uint, req *UpdateNoteRequest) (*NoteResponse, error)
	DeleteNote(id uint) error
}

type notesService struct {
	db *gorm.DB
}

func NewNotesService(dbConn *gorm.DB) NotesService {
	return &notesService{db: dbConn}
}

func (s *notesService) ListFolderTree() ([]NoteFolderTreeResponse, error) {
	var folders []NoteFolderEntity
	var notes []NoteEntity

	if err := s.db.Order("position ASC").Order("name ASC").Order("id ASC").Find(&folders).Error; err != nil {
		return nil, err
	}
	if err := s.db.Order("position ASC").Order("updated_at DESC").Order("id ASC").Find(&notes).Error; err != nil {
		return nil, err
	}

	nodesByID := make(map[uint]*NoteFolderTreeResponse, len(folders))
	childrenByParent := make(map[uint][]*NoteFolderTreeResponse)
	var roots []*NoteFolderTreeResponse

	for _, folder := range folders {
		folderNode := &NoteFolderTreeResponse{
			ID:       folder.ID,
			Name:     folder.Name,
			Position: folder.Position,
			ParentID: folder.ParentID,
			Children: []NoteFolderTreeResponse{},
			Notes:    []NoteResponse{},
		}
		nodesByID[folder.ID] = folderNode
		if folder.ParentID == nil {
			roots = append(roots, folderNode)
			continue
		}
		childrenByParent[*folder.ParentID] = append(childrenByParent[*folder.ParentID], folderNode)
	}

	for _, note := range notes {
		folderNode, ok := nodesByID[note.FolderID]
		if !ok {
			continue
		}
		folderNode.Notes = append(folderNode.Notes, mapNoteEntity(note))
	}

	var buildTree func(*NoteFolderTreeResponse) NoteFolderTreeResponse
	buildTree = func(node *NoteFolderTreeResponse) NoteFolderTreeResponse {
		result := *node
		for _, child := range childrenByParent[node.ID] {
			result.Children = append(result.Children, buildTree(child))
		}
		return result
	}

	response := make([]NoteFolderTreeResponse, 0, len(roots))
	for _, root := range roots {
		response = append(response, buildTree(root))
	}
	return response, nil
}

func (s *notesService) CreateFolder(req *CreateFolderRequest) (*NoteFolderTreeResponse, error) {
	if req.Position < 0 {
		return nil, errors.New("position must be a non-negative integer")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("folder name is required")
	}
	if req.ParentID != nil {
		if err := s.ensureFolderExists(*req.ParentID); err != nil {
			return nil, err
		}
	}

	entity := NoteFolderEntity{Name: name, ParentID: req.ParentID, Position: req.Position}
	if err := s.db.Create(&entity).Error; err != nil {
		return nil, err
	}

	return &NoteFolderTreeResponse{
		ID:       entity.ID,
		Name:     entity.Name,
		Position: entity.Position,
		ParentID: entity.ParentID,
		Children: []NoteFolderTreeResponse{},
		Notes:    []NoteResponse{},
	}, nil
}

func (s *notesService) UpdateFolder(id uint, req *UpdateFolderRequest) (*NoteFolderTreeResponse, error) {
	if req.Move != nil && (req.Name != nil || req.Position != nil || req.ParentID != nil) {
		return nil, errors.New("a folder move must be submitted separately")
	}
	var updated *NoteFolderTreeResponse
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if req.Move != nil || req.ParentID != nil {
			// Serialize hierarchy changes before checking ancestry, including opposing moves.
			var ids []uint
			if err := tx.Model(&NoteFolderEntity{}).Clauses(clause.Locking{Strength: "UPDATE"}).
				Order("id").Pluck("id", &ids).Error; err != nil {
				return err
			}
		}
		var err error
		updated, err = (&notesService{db: tx}).updateFolder(id, req)
		return err
	})
	return updated, err
}

func (s *notesService) updateFolder(id uint, req *UpdateFolderRequest) (*NoteFolderTreeResponse, error) {
	if req.Position != nil && *req.Position < 0 {
		return nil, errors.New("position must be a non-negative integer")
	}
	var entity NoteFolderEntity
	if err := s.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("folder not found")
		}
		return nil, err
	}

	if req.Name != nil {
		trimmedName := strings.TrimSpace(*req.Name)
		if trimmedName == "" {
			return nil, errors.New("folder name is required")
		}
		entity.Name = trimmedName
	}

	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, errors.New("folder cannot be its own parent")
		}
		if err := s.ensureFolderExists(*req.ParentID); err != nil {
			return nil, err
		}
		if cycle, err := s.wouldCreateCycle(id, *req.ParentID); err != nil {
			return nil, err
		} else if cycle {
			return nil, errors.New("folder parent cannot be a descendant")
		}
		entity.ParentID = req.ParentID
	}

	if req.Position != nil {
		entity.Position = *req.Position
	}
	if req.Move != nil {
		if err := s.placeFolder(&entity, *req.Move); err != nil {
			return nil, err
		}
	}
	if err := s.db.Save(&entity).Error; err != nil {
		return nil, err
	}

	return &NoteFolderTreeResponse{
		ID:       entity.ID,
		Name:     entity.Name,
		Position: entity.Position,
		ParentID: entity.ParentID,
		Children: []NoteFolderTreeResponse{},
		Notes:    []NoteResponse{},
	}, nil
}

func (s *notesService) placeFolder(folder *NoteFolderEntity, move FolderMove) error {
	if move.TargetID == 0 || move.TargetID == folder.ID {
		return errors.New("choose another folder as the destination")
	}
	var target NoteFolderEntity
	if err := s.db.First(&target, move.TargetID).Error; err != nil {
		return err
	}
	switch move.Placement {
	case "inside":
		folder.ParentID = &target.ID
	case "before", "after":
		folder.ParentID = target.ParentID
	default:
		return errors.New("invalid folder placement")
	}
	if folder.ParentID != nil {
		if cycle, err := s.wouldCreateCycle(folder.ID, *folder.ParentID); err != nil {
			return err
		} else if cycle {
			return errors.New("cannot move a folder into its own subtree")
		}
	}
	var siblings []NoteFolderEntity
	query := s.db.Where("id <> ?", folder.ID)
	if folder.ParentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *folder.ParentID)
	}
	if err := query.Order("position, name, id").Find(&siblings).Error; err != nil {
		return err
	}
	index := len(siblings)
	if move.Placement != "inside" {
		index = slices.IndexFunc(siblings, func(item NoteFolderEntity) bool { return item.ID == target.ID })
		if index < 0 {
			return errors.New("destination folder not found")
		}
		if move.Placement == "after" {
			index++
		}
	}
	folder.Position = index
	for i, sibling := range siblings {
		position := i
		if i >= index {
			position++
		}
		if sibling.Position != position {
			if err := s.db.Model(&sibling).Update("position", position).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *notesService) DeleteFolder(id uint) error {
	result := s.db.Delete(&NoteFolderEntity{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("folder not found")
	}
	return nil
}

func (s *notesService) CreateNote(req *CreateNoteRequest) (*NoteResponse, error) {
	noteType := req.Type
	if noteType == "" {
		noteType = NoteTypeDiary
	}
	if err := validateNoteType(noteType); err != nil {
		return nil, err
	}
	bookmarkURL, err := normalizeBookmarkURL(req.URL)
	if err != nil {
		return nil, err
	}
	endDate, err := normalizeEndDate(req.EndDate)
	if err != nil {
		return nil, err
	}
	if req.Position < 0 {
		return nil, errors.New("position must be a non-negative integer")
	}
	if err := s.ensureFolderExists(req.FolderID); err != nil {
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("note title is required")
	}

	styleJSON, err := marshalStyle(req.Style)
	if err != nil {
		return nil, err
	}

	entity := NoteEntity{
		FolderID:    req.FolderID,
		Type:        noteType,
		Position:    req.Position,
		Title:       title,
		Content:     req.Content,
		URL:         bookmarkURL,
		Description: req.Description,
		EndDate:     endDate,
		Completed:   req.Completed,
		StyleJSON:   styleJSON,
	}
	if err := s.db.Create(&entity).Error; err != nil {
		return nil, err
	}

	response := mapNoteEntity(entity)
	return &response, nil
}

func (s *notesService) UpdateNote(id uint, req *UpdateNoteRequest) (*NoteResponse, error) {
	if req.Position != nil && *req.Position < 0 {
		return nil, errors.New("position must be a non-negative integer")
	}
	var entity NoteEntity
	if err := s.db.First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("note not found")
		}
		return nil, err
	}

	if req.FolderID != nil {
		if err := s.ensureFolderExists(*req.FolderID); err != nil {
			return nil, err
		}
		entity.FolderID = *req.FolderID
	}
	if req.Type != nil {
		if err := validateNoteType(*req.Type); err != nil {
			return nil, err
		}
		entity.Type = *req.Type
	}
	if req.Title != nil {
		trimmedTitle := strings.TrimSpace(*req.Title)
		if trimmedTitle == "" {
			return nil, errors.New("note title is required")
		}
		entity.Title = trimmedTitle
	}
	if req.Content != nil {
		entity.Content = *req.Content
	}
	if req.URL != nil {
		bookmarkURL, err := normalizeBookmarkURL(*req.URL)
		if err != nil {
			return nil, err
		}
		entity.URL = bookmarkURL
	}
	if req.Description != nil || req.descriptionSet {
		entity.Description = req.Description
	}
	if req.EndDate != nil {
		endDate, err := normalizeEndDate(req.EndDate)
		if err != nil {
			return nil, err
		}
		entity.EndDate = endDate
	}
	if req.Completed != nil {
		entity.Completed = *req.Completed
	}
	if req.Position != nil {
		entity.Position = *req.Position
	}
	if req.Style != nil {
		styleJSON, err := marshalStyle(*req.Style)
		if err != nil {
			return nil, err
		}
		entity.StyleJSON = styleJSON
	}

	if err := s.db.Save(&entity).Error; err != nil {
		return nil, err
	}

	response := mapNoteEntity(entity)
	return &response, nil
}

func (s *notesService) DeleteNote(id uint) error {
	result := s.db.Delete(&NoteEntity{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("note not found")
	}
	return nil
}

func (s *notesService) ensureFolderExists(folderID uint) error {
	var count int64
	if err := s.db.Model(&NoteFolderEntity{}).Where("id = ?", folderID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("folder not found")
	}
	return nil
}

func (s *notesService) wouldCreateCycle(folderID uint, candidateParentID uint) (bool, error) {
	current := candidateParentID
	for {
		if current == folderID {
			return true, nil
		}
		var parent NoteFolderEntity
		if err := s.db.Select("id", "parent_id").First(&parent, current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
		if parent.ParentID == nil {
			return false, nil
		}
		current = *parent.ParentID
	}
}

func mapNoteEntity(entity NoteEntity) NoteResponse {
	bookmarkURL := ""
	if entity.URL != nil {
		bookmarkURL = *entity.URL
	}
	style := NoteStyle{
		TextColor:       "#1f2937",
		BackgroundColor: "#ffffff",
		FontSize:        16,
	}
	if entity.StyleJSON != "" {
		_ = json.Unmarshal([]byte(entity.StyleJSON), &style)
	}
	return NoteResponse{
		ID:          entity.ID,
		FolderID:    entity.FolderID,
		Type:        entity.Type,
		Position:    entity.Position,
		Title:       entity.Title,
		Content:     entity.Content,
		URL:         bookmarkURL,
		Description: entity.Description,
		EndDate:     entity.EndDate,
		Completed:   entity.Completed,
		Style:       style,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

func validateNoteType(value string) error {
	switch value {
	case NoteTypeDiary, NoteTypeBuyList, NoteTypeTasksList, NoteTypeLinks:
		return nil
	default:
		return errors.New("note type must be buy_list, tasks_list, diary or links")
	}
}

var ErrInvalidBookmarkURL = errors.New("URL must be an absolute HTTP or HTTPS address without credentials or spaces")

func normalizeBookmarkURL(value string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Hostname() == "" || parsed.User != nil || strings.ContainsAny(value, `\`) ||
		strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return nil, ErrInvalidBookmarkURL
	}
	return &value, nil
}

func normalizeEndDate(value *string) (*string, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	if _, err := time.Parse(time.DateOnly, *value); err != nil {
		return nil, errors.New("end date must be a valid date in YYYY-MM-DD format")
	}
	return value, nil
}

func marshalStyle(style NoteStyle) (string, error) {
	if style.TextColor == "" {
		style.TextColor = "#1f2937"
	}
	if style.BackgroundColor == "" {
		style.BackgroundColor = "#ffffff"
	}
	if style.FontSize <= 0 {
		style.FontSize = 16
	}

	raw, err := json.Marshal(style)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
