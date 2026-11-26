package postgres

import "file-storage-service/pkg/postgres"

type Repository struct {
	client *postgres.Client
}

func New(client *postgres.Client) *Repository {
	return &Repository{client: client}
}
