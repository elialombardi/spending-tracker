package notes

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrFolderPathNotFound  = errors.New("folder path not found; use the exact names starting at the root")
	ErrFolderPathAmbiguous = errors.New("folder path is ambiguous; rename duplicate sibling folders in Notes")
)

func CreateNoteAtPath(db *gorm.DB, path string, req CreateNoteRequest) (*NoteResponse, error) {
	var note *NoteResponse
	err := db.Transaction(func(tx *gorm.DB) error {
		var parent *uint
		for _, segment := range strings.Split(path, "/") {
			query := tx.Model(&NoteFolderEntity{}).Where("name = ?", strings.TrimSpace(segment))
			if parent == nil {
				query = query.Where("parent_id IS NULL")
			} else {
				query = query.Where("parent_id = ?", *parent)
			}
			var ids []uint
			if err := query.Limit(2).Pluck("id", &ids).Error; err != nil {
				return err
			}
			switch len(ids) {
			case 0:
				return ErrFolderPathNotFound
			case 1:
				parent = &ids[0]
			default:
				return ErrFolderPathAmbiguous
			}
		}
		req.FolderID = *parent
		var err error
		note, err = NewNotesService(tx).CreateNote(&req)
		return err
	})
	return note, err
}
