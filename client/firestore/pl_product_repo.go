package firestore

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/danifx/pl-db/models"
	"github.com/danifx/pl-db/repository"
)

type PLProductRepository struct {
	client     *firestore.Client
	collection string
}

func NewPLProductRepository(client *firestore.Client) repository.PLProductRepository {
	return &PLProductRepository{
		client:     client,
		collection: "pl_products",
	}
}

func (r *PLProductRepository) Save(ctx context.Context, p *models.PLProduct) error {
	p.UpdatedAt = time.Now()
	_, err := r.client.Collection(r.collection).Doc(p.ID).Set(ctx, p)
	return err
}

func (r *PLProductRepository) GetByID(ctx context.Context, id string) (*models.PLProduct, error) {
	doc, err := r.client.Collection(r.collection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}
	var p models.PLProduct
	if err := doc.DataTo(&p); err != nil {
		return nil, err err
	}
	return &p, nil
}

func (r *PLProductRepository) AddPrice(ctx context.Context, price *models.PLPrice) error {
	price.FetchedAt = time.Now()
	// Salvataggio nella sottocollezione prezzi del prodotto
	_, err := r.client.Collection(r.collection).Doc(price.ProductID).
		Collection("prices").NewDoc().Set(ctx, price)
	return err
}