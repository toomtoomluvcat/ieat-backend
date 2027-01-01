package v1

import (
	"log"
	"strconv"
	"time"

	"ieat-backend/internal/usecase"

	"github.com/gofiber/fiber/v3"
)

type salesController struct{ sales usecase.Sales }

type dailySaleResponse struct {
	Date  string `json:"date" example:"2027-01-01"`
	Total int32  `json:"total"`
}

type salesResponse struct {
	Sales []dailySaleResponse `json:"sales"`
}

type topMenuResponse struct {
	Name  string `json:"name"`
	Total int32  `json:"total"`
}

type topMenusResponse struct {
	TopMenus []topMenuResponse `json:"topmenus"`
}

func NewSaleRoutes(r fiber.Router, s usecase.Sales) {
	c := salesController{sales: s}
	r.Get("/me/sales", c.GetMySales)
	r.Get("/me/sales/top-menus", c.GetTopMenus)
}

// GetMySales godoc
// @Summary      Daily sales of the restaurant
// @Description  Returns total sales per day for the past number of days, including today, newest first
// @Tags         sales
// @Produce      json,plain
// @Param        days  query     int     false  "Number of days to look back"  default(7)  minimum(1)  maximum(30)
// @Success      200   {object}  salesResponse
// @Failure      400   {string}  string  "days must be between 1 and 30"
// @Failure      500   {string}  string  "internal server error"
// @Router       /api/v1/me/sales [get]
func (s *salesController) GetMySales(c fiber.Ctx) error {
	days, err := strconv.Atoi(c.Query("days", "7"))

	if err != nil || days < 1 || days > 30 {
		return fiber.NewError(fiber.ErrBadRequest.Code, "days must be between 1 and 30")
	}

	email := "kitsadababthong@gmail.com"
	rows, err := s.sales.GetDailySales(c.Context(), email, days)
	if err != nil {
		log.Println("get daily sales failed,", err)
		return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
	}

	res := salesResponse{Sales: make([]dailySaleResponse, 0, len(rows))}
	for _, row := range rows {
		res.Sales = append(res.Sales, dailySaleResponse{Date: row.Date, Total: row.Total})
	}

	return c.JSON(res)
}

// GetTopMenus godoc
// @Summary      Top menus by revenue for a day
// @Description  Returns the menus with the highest revenue on the given date, highest first. total is the revenue, not the quantity sold
// @Tags         sales
// @Produce      json,plain
// @Param        date   query     string  false  "Date (YYYY-MM-DD). Defaults to today in Thailand time"  format(date)
// @Param        limit  query     int     false  "Maximum number of menus to return"  default(5)  minimum(1)
// @Success      200    {object}  topMenusResponse
// @Failure      400    {string}  string  "invalid limit or date"
// @Failure      500    {string}  string  "internal server error"
// @Router       /api/v1/me/sales/top-menus [get]
func (s *salesController) GetTopMenus(c fiber.Ctx) error {
	limit, err := strconv.Atoi(c.Query("limit", "5"))

	if err != nil || limit < 1 {
		return fiber.NewError(fiber.ErrBadRequest.Code, "limit must more than 0")
	}

	today := time.Now().In(time.FixedZone("ICT", 7*60*60)).Format("2006-01-02")
	date := c.Query("date", today)
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fiber.NewError(fiber.ErrBadRequest.Code, "date must be format YYYY-MM-DD")
	}

	email := "kitsadababthong@gmail.com"
	rows, err := s.sales.GetTopMenus(c.Context(), email, date, limit)
	if err != nil {
		return fiber.NewError(fiber.ErrInternalServerError.Code, "internal server error")
	}

	res := topMenusResponse{TopMenus: make([]topMenuResponse, 0, len(rows))}
	for _, row := range rows {
		res.TopMenus = append(res.TopMenus, topMenuResponse{Name: row.Name, Total: row.Total})
	}

	return c.JSON(res)
}
