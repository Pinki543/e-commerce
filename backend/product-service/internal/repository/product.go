package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"e-commerce/product-service/internal/model"
)

type ProductRepository struct {
	DB *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		DB: db,
	}
}

func (r *ProductRepository) GetAllProducts(
	ctx context.Context,
) ([]model.Product, error) {

	query := `
        SELECT id, title, description, price, stock,sku, brand_id, category_id, is_active,created_at, updated_at
        FROM products
		WHERE is_active = true
        ORDER BY id DESC
    `

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product

	for rows.Next() {
		var p model.Product

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Description,
			&p.Price,
			&p.Stock,
			&p.SKU,
			&p.BrandID,
			&p.CategoryID,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *ProductRepository) GetProductByID(
	ctx context.Context,
	id int64,
) (model.Product, error) {

	query := `
        SELECT id, title, description, price, stock,sku, brand_id, category_id, is_active,created_at, updated_at
        FROM products
        WHERE id = $1
    `

	var p model.Product

	err := r.DB.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Title,
		&p.Description,
		&p.Price,
		&p.Stock,
		&p.SKU,
		&p.BrandID,
		&p.CategoryID,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err != nil {
		return model.Product{}, err
	}

	return p, nil
}

func (r *ProductRepository) CreateProduct(
	ctx context.Context,
	p model.Product,
) (int64, error) {

	query := `
        INSERT INTO products (
            title, description, price, stock, sku, brand_id, category_id
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `

	var id int64

	err := r.DB.QueryRow(
		ctx,
		query,
		p.Title,
		p.Description,
		p.Price,
		p.Stock,
		p.SKU,
		p.BrandID,
		p.CategoryID,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *ProductRepository) UpdateProduct(
	ctx context.Context,
	id int64,
	p model.Product,
) error {

	query := `
        UPDATE products
        SET title = $1,
            description = $2,
            price = $3,
            stock = $4,
            sku = $5,
            brand_id = $6,
            category_id = $7,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $8
    `

	result, err := r.DB.Exec(
		ctx,
		query,
		p.Title,
		p.Description,
		p.Price,
		p.Stock,
		p.SKU,
		p.BrandID,
		p.CategoryID,
		id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *ProductRepository) DeleteProduct(
	ctx context.Context,
	id int64,
) error {

	query := `UPDATE products SET is_active = FALSE,updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND is_active = TRUE;`

	result, err := r.DB.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *ProductRepository) GetProductsWithPagination(
	ctx context.Context,
	search string,
	minPrice *decimal.Decimal,
	maxPrice *decimal.Decimal,
	categoryID *int64,
	brandID *int64,
	sort string,
	limit, offset int,
) ([]model.Product, error) {

	var orderBy string

	switch sort {
	case "price_asc":
		orderBy = "p.price ASC, p.id ASC"
	case "price_desc":
		orderBy = "p.price DESC, p.id DESC"
	default:
		orderBy = "p.created_at DESC, p.id DESC"
	}

	// 	query :=`
	//     SELECT id, title, description, price, stock,sku, brand_id, category_id, is_active,created_at, updated_at
	//     FROM products
	//     WHERE is_active = TRUE
	//     AND title ILIKE $1
	// 	AND ($2::numeric IS NULL OR price >= $2)
	// 	AND ($3::numeric IS NULL OR price <= $3)
	// 	AND ($4::bigint IS NULL OR category_id = $4)
	// 	AND ($5::bigint IS NULL OR brand_id = $5)
	//     ORDER BY ` + orderBy + `
	//     LIMIT $6 OFFSET $7
	// `

	query := `SELECT p.id,p.title,p.description,p.price,p.stock,p.sku,p.brand_id,COALESCE(b.name, '') AS brand_name,p.category_id,COALESCE(c.name, '')  AS category_name,p.is_active,p.created_at,p.updated_at
	FROM products p
	LEFT JOIN brands b ON p.brand_id = b.id
	LEFT JOIN categories c ON p.category_id = c.id
	WHERE p.is_active = TRUE
    AND p.title ILIKE $1
	AND ($2::numeric IS NULL OR p.price >= $2)
	AND ($3::numeric IS NULL OR p.price <= $3)
	AND ($4::bigint IS NULL OR p.category_id = $4)
	AND ($5::bigint IS NULL OR p.brand_id = $5)
    ORDER BY ` + orderBy + `
    LIMIT $6 OFFSET $7
	`

	searchPattern := "%" + search + "%"
	rows, err := r.DB.Query(ctx, query, searchPattern, minPrice, maxPrice, categoryID, brandID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	productIDs := make([]int64, 0)

	for rows.Next() {
		var p model.Product

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Description,
			&p.Price,
			&p.Stock,
			&p.SKU,
			&p.BrandID,
			&p.BrandName,
			&p.CategoryID,
			&p.CategoryName,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		products = append(products, p)
		productIDs = append(productIDs, p.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(productIDs) == 0 {
    return products, nil
	}

	imagesByProduct, err := r.GetProductImages(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	for i := range products {
		products[i].Images = imagesByProduct[products[i].ID]
	}

	return products, nil
}

func (r *ProductRepository) CountProducts(
	ctx context.Context,
	search string,
	minPrice *decimal.Decimal,
	maxPrice *decimal.Decimal,
	categoryID *int64,
	brandID *int64,
) (int64, error) {

	query := `
        SELECT COUNT(*)
        FROM products
        WHERE is_active = TRUE
		AND title ILIKE $1
		AND ($2::numeric IS NULL OR price >= $2)
    	AND ($3::numeric IS NULL OR price <= $3)
		AND ($4::bigint IS NULL OR category_id = $4)
		AND ($5::bigint IS NULL OR brand_id = $5)
    `

	var total int64

	err := r.DB.QueryRow(ctx, query, "%"+search+"%", minPrice, maxPrice, categoryID, brandID).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}



func (r *ProductRepository) GetProductImages(
    ctx context.Context,
    productIDs []int64,
) (map[int64][]string, error) {

    query := `
        SELECT product_id, image_url
        FROM product_images
        WHERE product_id = ANY($1)
        ORDER BY is_primary DESC, id ASC
    `

    rows, err := r.DB.Query(ctx, query, productIDs)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    imagesByProduct := make(map[int64][]string)

    for rows.Next() {
        var productID int64
        var imageURL string

        if err := rows.Scan(&productID, &imageURL); err != nil {
            return nil, err
        }

        imagesByProduct[productID] = append(
            imagesByProduct[productID],
            imageURL,
        )
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return imagesByProduct, nil
}
