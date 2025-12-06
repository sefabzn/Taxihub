package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/internal/dto"
	"github.com/sefabzn/TaxiHub/pkg/utils"
)

type DriverHandler struct {
	service domain.DriverService
	logger  *slog.Logger
}

func NewDriverHandler(e *echo.Echo, service domain.DriverService, logger *slog.Logger) {
	h := &DriverHandler{
		service: service,
		logger:  logger,
	}

	// Route Gruplaması
	g := e.Group("/drivers")

	g.POST("", h.RegisterDriver)
	g.GET("", h.ListDrivers)
	g.GET("/nearby", h.FindNearbyDrivers)
	g.PUT("/:id", h.UpdateDriver)
}

func (h *DriverHandler) RegisterDriver(c echo.Context) error {
	var req dto.CreateDriverRequest
	// JSON body'yi DTO'ya bind et
	if err := c.Bind(&req); err != nil {
		h.logger.Warn("Failed to bind driver request", "error", err)
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request format", err))
	}

	// DTOyu handler'da validate ediyoruz
	if err := c.Validate(req); err != nil {
		h.logger.Warn("Validation failed", "error", err)
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Validation failed", err))
	}

	// DTO -> Domain Mapping
	driver := &domain.Driver{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Plate:     req.Plate,
		TaxiType:  req.TaxiType,
		CarBrand:  req.CarBrand,
		CarModel:  req.CarModel,
		Location: domain.Location{
			Lat: req.Location.Lat,
			Lon: req.Location.Lon,
		},
	}

	id, err := h.service.RegisterDriver(c.Request().Context(), driver)
	if err != nil {
		h.logger.Error("Failed to register driver", "error", err)
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("The driver could not be saved.", err))
	}

	h.logger.Info("Driver registered", "id", id)
	return c.JSON(http.StatusCreated, utils.SuccessResponse("The driver was successfully created.", map[string]string{
		"id": id,
	}))
}

func (h *DriverHandler) ListDrivers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))

	drivers, err := h.service.ListDrivers(c.Request().Context(), page, pageSize)
	if err != nil {
		h.logger.Error("Failed to list drivers", "error", err)
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Drivers could not be listed", err))
	}

	// Domain -> DTO Mapping
	// Driver Response DTOsu ile Domain.Driver entity'si şuanki uygulamada aynı olduğu için
	// gereksiz kod yazıyoruz gibi düşünülebilir fakat
	// uygulamanın ölçeklenebilir olması için bu şekilde yapıyoruz.
	driverDTOs := make([]dto.DriverResponse, len(drivers))
	for i, d := range drivers {
		driverDTOs[i] = dto.DriverResponse{
			ID:        d.ID,
			FirstName: d.FirstName,
			LastName:  d.LastName,
			Plate:     d.Plate,
			TaxiType:  d.TaxiType,
			CarBrand:  d.CarBrand,
			CarModel:  d.CarModel,
			Location: dto.LocationRequest{
				Lat: d.Location.Lat,
				Lon: d.Location.Lon,
			},
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		}
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Drivers listed", driverDTOs))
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
		h.logger.Error("Failed to find nearby drivers", "error", err)
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("An error occurred while searching for a driver nearby", err))
	}

	// Domain -> DTO Mapping
	nearbyDTOs := make([]dto.NearbyDriverResponse, len(results))
	for i, r := range results {
		nearbyDTOs[i] = dto.NearbyDriverResponse{
			FirstName:  r.FirstName,
			LastName:   r.LastName,
			Plate:      r.Plate,
			DistanceKm: r.DistanceKm,
		}
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Nearby drivers found", nearbyDTOs))
}

func (h *DriverHandler) UpdateDriver(c echo.Context) error {
	id := c.Param("id")
	var req dto.UpdateDriverRequest

	if err := c.Bind(&req); err != nil {
		h.logger.Warn("Failed to bind update driver request", "error", err)
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request format", err))
	}
	// Update DTOyu handler'da validate ediyoruz
	if err := c.Validate(req); err != nil {
		h.logger.Warn("Validation failed", "error", err)
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Validation failed", err))
	}
	// DTO -> Domain Mapping Partial update için geçerli çünkü
	// updateDriverRequest DTO'sunu partial update için uygun validasyonlarla tasarladık
	driver := &domain.Driver{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Plate:     req.Plate,
		TaxiType:  req.TaxiType,
		CarBrand:  req.CarBrand,
		CarModel:  req.CarModel,
		Location: domain.Location{
			Lat: req.Location.Lat,
			Lon: req.Location.Lon,
		},
	}

	if err := h.service.UpdateDriver(c.Request().Context(), id, driver); err != nil {
		h.logger.Error("Failed to update driver", "id", id, "error", err)
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("The driver could not be updated", err))
	}

	h.logger.Info("Driver updated", "id", id)
	return c.JSON(http.StatusOK, utils.SuccessResponse("The driver has been successfully updated.", nil))
}
