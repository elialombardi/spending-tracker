package locations

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type LocationService struct {
	db *gorm.DB
}

func NewLocationService(database *gorm.DB) *LocationService {
	return &LocationService{db: database}
}

func (s *LocationService) ListLocations() ([]LocationEntity, error) {
	var locations []LocationEntity
	err := s.db.Preload("Tags", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("name ASC")
	}).Order("id ASC").Find(&locations).Error
	return locations, err
}

func (s *LocationService) GetLocation(id int) (LocationEntity, error) {
	var location LocationEntity
	err := s.db.Preload("Tags", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("name ASC")
	}).First(&location, "id = ?", id).Error
	return location, err
}

func (s *LocationService) CreateLocation(payload LocationEntity, tags []string) (LocationEntity, error) {
	var created LocationEntity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		payload.ID = 0
		if err := tx.Create(&payload).Error; err != nil {
			return err
		}
		if err := s.replaceLocationTagsTx(tx, payload.ID, tags); err != nil {
			return err
		}
		return tx.Preload("Tags", func(q *gorm.DB) *gorm.DB {
			return q.Order("name ASC")
		}).First(&created, "id = ?", payload.ID).Error
	})
	return created, err
}

func (s *LocationService) UpdateLocation(id int, payload LocationEntity, tags []string) (LocationEntity, error) {
	var updated LocationEntity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var existing LocationEntity
		if err := tx.First(&existing, "id = ?", id).Error; err != nil {
			return err
		}
		existing.Title = payload.Title
		existing.URL = payload.URL
		existing.Lat = payload.Lat
		existing.Lng = payload.Lng
		existing.Description = payload.Description
		if err := tx.Save(&existing).Error; err != nil {
			return err
		}
		if err := tx.Where("location_id = ?", id).Delete(&LocationTagEntity{}).Error; err != nil {
			return err
		}
		if err := s.replaceLocationTagsTx(tx, id, tags); err != nil {
			return err
		}
		return tx.Preload("Tags", func(q *gorm.DB) *gorm.DB {
			return q.Order("name ASC")
		}).First(&updated, "id = ?", id).Error
	})
	return updated, err
}

func (s *LocationService) DeleteLocation(id int) (bool, error) {
	result := s.db.Delete(&LocationEntity{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (s *LocationService) ToggleLocationTag(id int, tagName string, present bool) (LocationEntity, error) {
	var location LocationEntity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&LocationEntity{}, "id = ?", id).Error; err != nil {
			return err
		}
		tag, err := s.ensureTagTx(tx, tagName)
		if err != nil {
			return err
		}
		if present {
			join := LocationTagEntity{LocationID: id, TagID: tag.ID}
			if err := tx.FirstOrCreate(&join, join).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("location_id = ? AND tag_id = ?", id, tag.ID).Delete(&LocationTagEntity{}).Error; err != nil {
				return err
			}
		}
		return tx.Preload("Tags", func(q *gorm.DB) *gorm.DB {
			return q.Order("name ASC")
		}).First(&location, "id = ?", id).Error
	})
	return location, err
}

func (s *LocationService) ListTags() ([]TagEntity, error) {
	var tags []TagEntity
	err := s.db.Order("name ASC").Find(&tags).Error
	return tags, err
}

func (s *LocationService) CreateTag(name string) error {
	return s.db.Create(&TagEntity{Name: name}).Error
}

func (s *LocationService) RenameTag(oldName, newName string) (bool, error) {
	result := s.db.Model(&TagEntity{}).Where("name = ?", oldName).Update("name", newName)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (s *LocationService) DeleteTag(name string) (bool, error) {
	result := s.db.Where("name = ?", name).Delete(&TagEntity{})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (s *LocationService) replaceLocationTagsTx(tx *gorm.DB, locationID int, tags []string) error {
	normalized := normalizeTags(tags)
	for _, tagName := range normalized {
		tag, err := s.ensureTagTx(tx, tagName)
		if err != nil {
			return err
		}
		join := LocationTagEntity{LocationID: locationID, TagID: tag.ID}
		if err := tx.FirstOrCreate(&join, join).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *LocationService) ensureTagTx(tx *gorm.DB, name string) (TagEntity, error) {
	var tag TagEntity
	err := tx.Where("name = ?", name).First(&tag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		tag = TagEntity{Name: name}
		if err := tx.Create(&tag).Error; err != nil {
			return TagEntity{}, err
		}
		return tag, nil
	}
	return tag, err
}

func normalizeTags(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}
