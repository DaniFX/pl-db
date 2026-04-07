package firestore

import (
	"github.com/DaniFX/pl-db/repository"
	ssgdb "github.com/DaniFX/ssg-db/client/firestore"
)

type Client struct {
	*ssgdb.Client // Eredita User(), Service(), App() etc.
}

func NewClient(baseClient *ssgdb.Client) *Client {
	return &Client{Client: baseClient}
}

func (c *Client) PLProduct() repository.PLProductRepository {
	return NewPLProductRepository(c.GetClient())
}

func (c *Client) PLAttachment() repository.PLAttachmentRepository {
	return NewPLAttachmentRepository(c.GetClient())
}
