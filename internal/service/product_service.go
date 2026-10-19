package service

import(
	"errors"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

// ErrInvalidProduct sinaliza dado de entrada inválido, que o handler traduz em 400
var ErrInvalidProduct = errors.New("article_id e prod_name são obrigatórios")

type ProductService struct {
	// Em struct ao declarar variaveis não usamos "=" como variaveis comuns, a varivel + 'espaço' + tipo
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

func (s *ProductService) GetAll() ([]model.Product, error){
	return s.repo.GetAll()
}

func (s *ProductService) GetByID(id string) (*model.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) Create(p *model.Product) error {
	if p.ArticleID == "" || p.ProdName == "" {
		return ErrInvalidProduct
	}

	return s.repo.Create(p)
}

func (s *ProductService) Update(p *model.Product) error {
	if p.ProdName == "" {
		return ErrInvalidProduct
	}

	return s.repo.Update(p)
}

func (s *ProductService) Delete(id string) error {
	return s.repo.Delete(id)
}
