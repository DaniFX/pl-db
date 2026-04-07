package firestore

import (
	"github.com/danifx/pl-db/repository"
	ssgdb "github.com/ssg/ssg-db/client/firestore"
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
