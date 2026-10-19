package repository

import (
	"database/sql"
	"errors"
	"log"

	"ecommerce-api/internal/model"
)

// ErrProductNotFound permite ao handler responder 404 sem conhecer o database/sql
var ErrProductNotFound = errors.New("produto não encontrado")

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAll() ([]model.Product, error) {

	query := `SELECT article_id, product_code, prod_name, product_type_no, product_type_name, image_url, created_at FROM product LIMIT 50`


		rows, err := r.db.Query(query)
		if err != nil {
			log.Println("Erro ao buscar produtos: ", err)
			return nil, err
		}
		defer rows.Close()

		var products []model.Product

		for rows.Next() {
			var p model.Product

			err := rows.Scan(
				&p.ArticleID, 
				&p.ProductCode, 
				&p.ProdName, 
				&p.ProductTypeNo, 
				&p.ProductTypeName, 
				&p.ImageURL, 
				&p.CreatedAt,
			)

			if err != nil {
				log.Println("Erro ao ler linha: ", err)
				continue
			}

			products = append(products, p)

	}

	return products, nil

}

func (r *ProductRepository) GetByID(id string) (*model.Product, error) {
	query := `SELECT article_id, product_code, prod_name, product_type_no, product_type_name, image_url, created_at FROM product WHERE article_id = $1`

	var p model.Product

	err := r.db.QueryRow(query, id).Scan(
		&p.ArticleID,
		&p.ProductCode,
		&p.ProdName,
		&p.ProductTypeNo,
		&p.ProductTypeName,
		&p.ImageURL,
		&p.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *ProductRepository) Create(p *model.Product) error {
	query := `INSERT INTO product (article_id, product_code, prod_name, product_type_no, product_type_name, image_url) VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`

	return r.db.QueryRow(query, p.ArticleID, p.ProductCode, p.ProdName, p.ProductTypeNo, p.ProductTypeName, p.ImageURL).Scan(&p.CreatedAt)
}

func (r *ProductRepository) Update(p *model.Product) error {
	query := `UPDATE product SET product_code = $2, prod_name = $3, product_type_no = $4, product_type_name = $5, image_url = $6 WHERE article_id = $1 RETURNING created_at`

	err := r.db.QueryRow(query, p.ArticleID, p.ProductCode, p.ProdName, p.ProductTypeNo, p.ProductTypeName, p.ImageURL).Scan(&p.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrProductNotFound
	}

	return err
}

func (r *ProductRepository) Delete(id string) error {
	result, err := r.db.Exec(`DELETE FROM product WHERE article_id = $1`, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrProductNotFound
	}

	return nil
}
