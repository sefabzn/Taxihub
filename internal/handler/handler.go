package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/pkg/utils"
)

type DriverHandler struct {
	service domain.DriverService
}

func NewDriverHandler(e *echo.Echo, service domain.DriverService) {
	h := &DriverHandler{
		service: service,
	}

	// Route Gruplaması
	g := e.Group("/drivers")

	g.POST("", h.RegisterDriver)
	g.GET("", h.ListDrivers)
	g.GET("/nearby", h.FindNearbyDrivers)
	g.PUT("/:id", h.UpdateDriver)
}

func (h *DriverHandler) RegisterDriver(c echo.Context) error {
	var driver domain.Driver
	// JSON body'yi struct'a bind et
	if err := c.Bind(&driver); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request format", err))
	}

	id, err := h.service.RegisterDriver(c.Request().Context(), &driver)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("The driver could not be saved.", err))
	}

	return c.JSON(http.StatusCreated, utils.SuccessResponse("The driver was successfully created.", map[string]string{
		"id": id,
	}))
}

func (h *DriverHandler) ListDrivers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))

	drivers, err := h.service.ListDrivers(c.Request().Context(), page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Drivers could not be listed", err))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Drivers listed", drivers))
}

func (h *DriverHandler) FindNearbyDrivers(c echo.Context) error {
	latStr := c.QueryParam("lat")
	lonStr := c.QueryParam("lon")
	taxiType := c.QueryParam("taxiType") // Opsiyonel olabilir

	if latStr == "" || lonStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Lat and lon parameters are required", nil))
	}

	lat, errLat := strconv.ParseFloat(latStr, 64)
	lon, errLon := strconv.ParseFloat(lonStr, 64)

	if errLat != nil || errLon != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid coordinate format", errors.New("lat and lon must be a float number")))
	}

	results, err := h.service.FindNearbyDrivers(c.Request().Context(), lat, lon, taxiType)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("An error occurred while searching for a driver nearby", err))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Nearby drivers found", results))
}

func (h *DriverHandler) UpdateDriver(c echo.Context) error {
	id := c.Param("id")
	var driver domain.Driver

	if err := c.Bind(&driver); err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request format", err))
	}

	if err := h.service.UpdateDriver(c.Request().Context(), id, &driver); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("The driver could not be updated", err))
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("The driver has been successfully updated.", nil))
}
