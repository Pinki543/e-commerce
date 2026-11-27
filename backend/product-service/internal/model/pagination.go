package model

type Pagination struct {
    CurrentPage  int   `json:"current_page"`
    PerPage      int   `json:"per_page"`
    TotalItems   int64 `json:"total_items"`
    TotalPages   int   `json:"total_pages"`
    HasNext      bool  `json:"has_next"`
    HasPrevious  bool  `json:"has_previous"`
}

type ProductListResponse struct {
    Data       []Product `json:"data"`
    Pagination Pagination `json:"pagination"`
}