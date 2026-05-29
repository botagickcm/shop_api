package storage

import "shop_api/internal/models"

type Storage interface {
	CreateItem(item models.Item) (string, error)

	GetItemByID(ID string) (models.Item, error)
	UpdateItem(ID string, item models.Item) error
	DeleteItem(id string) error

	GetAllWithFilters(params models.ItemQueryParams) ([]models.Item, int, error)

	CreateUser(user models.User) (string, error)
	GetUserByEmail(email string) (models.User, error)
}
