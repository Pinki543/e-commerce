package service

import (
	"context"
	"errors"

	"e-commerce/product-service/internal/model"
	"e-commerce/product-service/internal/repository"

	"github.com/shopspring/decimal"
)

type ProductService struct {
	Repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{
		Repo: repo,
	}
}

func (s *ProductService) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	return s.Repo.GetAllProducts(ctx)
}

func (s *ProductService) GetProductByID(ctx context.Context, id int64) (model.Product, error) {
	return s.Repo.GetProductByID(ctx, id)
}

func (s *ProductService) CreateProduct(ctx context.Context, p model.Product) (int64, error) {
	if p.Title == "" {
		return 0, errors.New("product title is required")
	}
	if p.Price <= 0 {
		return 0, errors.New("price must be greater than zero")
	}
	if p.Stock < 0 {
		return 0, errors.New("stock cannot be negative")
	}
	if p.SKU == "" {
		return 0, errors.New("SKU is required")
	}
	return s.Repo.CreateProduct(ctx, p)
}

func (s *ProductService) UpdateProduct(
	ctx context.Context,
	id int64,
	p model.Product,
) error {
	if p.Title == "" {
		return errors.New("product title is required")
	}
	if p.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	if p.Stock < 0 {
		return errors.New("stock cannot be negative")
	}
	if p.SKU == "" {
		return errors.New("SKU is required")
	}
	return s.Repo.UpdateProduct(ctx, id, p)
}

func (s *ProductService) DeleteProduct(
	ctx context.Context,
	id int64,
) error {
	return s.Repo.DeleteProduct(ctx, id)
}

func (s *ProductService) GetProductsWithPagination(
    ctx context.Context,
	search string,
	minPrice *decimal.Decimal,
	maxPrice *decimal.Decimal,
	categoryID *int64,
	brandID *int64,
	sort string,
	page, limit int,
) (model.ProductListResponse, error) {

	offset := (page - 1) * limit

    if minPrice != nil && maxPrice != nil {
    if minPrice.GreaterThan(*maxPrice) {
        return model.ProductListResponse{}, errors.New(
            "minimum price cannot be greater than maximum price",
        )
    }
}

	products, err := s.Repo.GetProductsWithPagination(
		ctx, search,minPrice,maxPrice, categoryID, brandID, sort, limit, offset,
	)
	if err != nil {
		return model.ProductListResponse{}, err
	}

	totalItems, err := s.Repo.CountProducts(ctx, search,minPrice, maxPrice, categoryID, brandID)
	if err != nil {
		return model.ProductListResponse{}, err
	}

	totalPages := int(
		(totalItems + int64(limit) - 1) / int64(limit),
	)

	response := model.ProductListResponse{
		Data: products,
		Pagination: model.Pagination{
			CurrentPage: page,
			PerPage:     limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
			HasNext:     page < totalPages,
			HasPrevious: page > 1 && totalPages > 0,
		},
	}

	return response, nil
}
