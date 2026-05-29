package storage

import (
	"database/sql"
	"fmt"
	"shop_api/internal/models"

	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("fail to open db %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("fail to connect to db %w", err)

	}
	return &PostgresStorage{db: db}, nil

}
func (s *PostgresStorage) Close() error {
	return s.db.Close()
}

func (s *PostgresStorage) CreateItem(item models.Item) (string, error) {
	query := `Insert into items (id, name, price) Values ($1, $2,$3)`
	_, err := s.db.Exec(query, item.ID, item.Name, item.Price)
	return item.ID, err
}

func (s *PostgresStorage) GetAllItems() ([]models.Item, error) {
	query := `select id, name, price from items`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Price)
		if err != nil {
			return nil, err
		}
		items = append(items, item)

	}
	return items, nil

}
func (s *PostgresStorage) GetItemByID(ID string) (models.Item, error) {
	query := `select id, name, price from items where id=$1`
	var item models.Item

	err := s.db.QueryRow(query, ID).Scan(&item.ID, &item.Name, &item.Price)

	if err == sql.ErrNoRows {
		return item, fmt.Errorf("item not found %w", err)
	}
	return item, err
}
func (s *PostgresStorage) GetUserByEmail(email string) (models.User, error) {
	query := `Select id,email, name, surname, password_hash, created_at from users where email=$1`
	var user models.User
	err := s.db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Name, &user.Surname, &user.PasswordHash, &user.Created_at)
	if err == sql.ErrNoRows {
		return user, fmt.Errorf("no user found %w", err)

	}
	return user, nil
}

func (s *PostgresStorage) UpdateItem(ID string, item models.Item) error {
	query := `Update items set name= $1, price =$2 where id=$3`
	results, err := s.db.Exec(query, &item.Name, &item.Price, ID)
	if err != nil {
		return err
	}
	rowsAffected, err := results.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no item found")
	}
	return nil

}
func (s *PostgresStorage) DeleteItem(ID string) error {
	query := `delete from items where id=$1`
	results, err := s.db.Exec(query, ID)
	if err != nil {
		return err
	}
	rowsAffected, err := results.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no item found")
	}
	return nil
}

func (s *PostgresStorage) GetAllWithFilters(params models.ItemQueryParams) ([]models.Item, int, error) {
	query := `Select id, name, price from items where 1=1`
	CountQuery := `Select Count(*) from items where 1=1`
	args := []interface{}{}
	argCounter := 1

	if params.Search != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argCounter)
		CountQuery += fmt.Sprintf(" AND name ILIKE $%d", argCounter)
		args = append(args, "%"+params.Search+"%")
		argCounter++
	}

	if params.Min > 0 {
		query += fmt.Sprintf(" AND price>= $%d", argCounter)
		CountQuery += fmt.Sprintf(" AND price>= $%d", argCounter)
		args = append(args, params.Min)
		argCounter++

	}

	if params.Max > 0 {
		query += fmt.Sprintf(" AND price<= $%d", argCounter)
		CountQuery += fmt.Sprintf(" AND price<= $%d", argCounter)
		args = append(args, params.Max)
		argCounter++

	}
	if params.Sort != "" {
		allowedSortFields := map[string]bool{
			"id":    true,
			"name":  true,
			"price": true,
		}
		if allowedSortFields[params.Sort] {
			order := "ASC"
			if params.Order == "desc" {
				order = "DESC"
			}
			query += fmt.Sprintf(" Order by %s %s", params.Sort, order)

		} else {
			query += fmt.Sprintf(" Order by id ASC ")

		}
	}

	if params.Limit <= 0 {
		params.Limit = 10
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	offset := (params.Page - 1) * params.Limit
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d ", argCounter, argCounter+1)
	args = append(args, params.Limit, offset)

	countArgs := args[:len(args)-2]
	var total int
	err := s.db.QueryRow(CountQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("errors with countquery : %w", err)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("errors with query : %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Price)
		if err != nil {
			return nil, 0, fmt.Errorf("errors with scanning:  %w", err)

		}
		items = append(items, item)

	}
	return items, total, nil

}

func (s *PostgresStorage) CreateUser(user models.User) (string, error) {
	query := `Insert into users (id,email,password_hash, name, surname, phone, role, is_active, created_at, updated_at)
	 Values ($1, $2,$3,$4, $5, $6, $7,$8,$9, $10)`
	_, err := s.db.Exec(query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Name,
		user.Surname,
		user.Phone,
		user.Role,
		user.IsActive,
		user.Created_at,
		user.Updated_at,
	)
	return user.ID, err

}
