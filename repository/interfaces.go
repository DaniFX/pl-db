package repository

import (
	"context"

	"github.com/danifx/pl-db/models"
)

type PLProductRepository interface {
	Save(ctx context.Context, p *models.PLProduct) error
	GetByID(ctx context.Context, id string) (*models.PLProduct, error)
	AddPrice(ctx context.Context, price *models.PLPrice) error
	GetPriceHistory(ctx context.Context, productID string) ([]models.PLPrice, error)
}

type PLAttachmentRepository interface {
	Add(ctx context.Context, a *models.PLAttachment) error
	GetByProduct(ctx context.Context, productID string) ([]models.PLAttachment, error)
	Delete(ctx context.Context, productID, attachmentURL string) error
}
