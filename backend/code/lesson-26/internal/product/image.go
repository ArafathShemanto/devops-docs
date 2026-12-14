package product

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxImageBytes = 2 << 20 // 2 MiB
	maxImages     = 8       // per product
)

var (
	ErrImageNotFound = errors.New("image not found")
	ErrTooManyImages = fmt.Errorf("a product can have at most %d images", maxImages)
)

// imageTypes are the pictures we take: the type read from the file's own
// bytes, and the extension it is stored under.
var imageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Image is one row of product_images (00003_catalog.sql). The file itself
// is in the store, under ObjectKey.
type Image struct {
	ID          int64
	ProductID   int64
	ObjectKey   string // products/5/<32 hex>.png
	ContentType string
	SizeBytes   int64
	CreatedAt   time.Time
}

func (Image) TableName() string { return "product_images" }

// AddImage stores data (already checked: a real picture of type ct) as one
// more image of the product.
func (s *Service) AddImage(ctx context.Context, productID int64, ct string, data []byte) (Image, error) {
	// A random name: nobody can guess other files' names, and the name the
	// client sent (maybe "../../main.go") is never used.
	name := make([]byte, 16)
	rand.Read(name)
	img := Image{
		ProductID:   productID,
		ObjectKey:   fmt.Sprintf("products/%d/%s%s", productID, hex.EncodeToString(name), imageTypes[ct]),
		ContentType: ct,
		SizeBytes:   int64(len(data)),
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the product: two uploads at the same moment count one after
		// the other, so a 9th image can't slip in.
		var p Product
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&p, productID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&Image{}).Where("product_id = ?", productID).Count(&n).Error; err != nil {
			return err
		}
		if n >= maxImages {
			return ErrTooManyImages
		}
		if err := tx.Create(&img).Error; err != nil {
			return err
		}
		// The file last: if writing it fails, the row above rolls back.
		return s.store.Put(ctx, img.ObjectKey, bytes.NewReader(data))
	})
	if err == nil {
		s.changed(ctx) // lists show the images
	}
	return img, err
}

// DeleteImage removes the row, then the file.
func (s *Service) DeleteImage(ctx context.Context, productID, imageID int64) error {
	var img Image
	res := s.db.WithContext(ctx).Clauses(clause.Returning{}).
		Where("id = ? AND product_id = ?", imageID, productID).Delete(&img)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrImageNotFound
	}
	s.changed(ctx)
	return s.store.Delete(ctx, img.ObjectKey)
}

// withImages loads p's images, oldest first.
func (s *Service) withImages(ctx context.Context, p *Product) error {
	return s.db.WithContext(ctx).Where("product_id = ?", p.ID).Order("id").Find(&p.Images).Error
}

// imagesByID is for Preload: each product's images, oldest first.
func imagesByID(db *gorm.DB) *gorm.DB { return db.Order("id") }
