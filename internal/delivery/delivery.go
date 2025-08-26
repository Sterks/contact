package delivery

import (
	"contact/internal/config"
	"contact/internal/domain"
	"contact/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	services *service.Services
}

func NewHandler(services *service.Services) *Handler {
	return &Handler{
		services: services,
	}
}

func (h *Handler) Init(cfg *config.Config) *gin.Engine {
	router := gin.Default()

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	h.initAPI(router, cfg)

	return router
}

// @Summary Get all contacts
// @Description Get a list of all contacts
// @Tags contacts
// @Accept json
// @Produce json
// @Success 200 {array} domain.Contact
// @Failure 500 {object} map[string]interface{}
// @Router /contacts [get]
func (h *Handler) getAllContacts(c *gin.Context) {
	contacts, err := h.services.IContactService.GetAllContacts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, contacts)
}

// @Summary Get contacts with dynamic query
// @Description Get contacts with OData-like query parameters
// @Tags contacts
// @Accept json
// @Produce json
// @Param $filter query string false "Filter expression (e.g., name eq 'John')"
// @Param $orderby query string false "Order by expression (e.g., name asc, email desc)"
// @Param $top query int false "Number of records to return"
// @Param $skip query int false "Number of records to skip"
// @Param $select query string false "Fields to select (e.g., name,email)"
// @Param $search query string false "Search term"
// @Param $count query string false "Include count in response"
// @Success 200 {object} domain.QueryResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /contacts/query [get]
func (h *Handler) getContactsWithQuery(c *gin.Context) {
	// Парсим параметры запроса
	options := domain.ParseQueryOptions(c.Request.URL.Query())

	result, err := h.services.IContactService.GetContactsWithQuery(options)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary Create a new contact
// @Description Create a new contact with the provided information
// @Tags contacts
// @Accept json
// @Produce json
// @Param contact body domain.Contact true "Contact information"
// @Success 201 {object} domain.Contact
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /contacts [post]
func (h *Handler) createContact(c *gin.Context) {
	var contact domain.Contact
	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.services.IContactService.CreateContact(contact)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, contact)
}

// @Summary Get contact by ID
// @Description Get a specific contact by its ID
// @Tags contacts
// @Accept json
// @Produce json
// @Param id path string true "Contact ID"
// @Success 200 {object} domain.Contact
// @Failure 500 {object} map[string]interface{}
// @Router /contacts/{id} [get]
func (h *Handler) getContactById(c *gin.Context) {
	id := c.Param("id")
	contact, err := h.services.IContactService.GetContactById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, contact)
}

// @Summary Update contact
// @Description Update an existing contact by ID
// @Tags contacts
// @Accept json
// @Produce json
// @Param id path string true "Contact ID"
// @Param contact body domain.Contact true "Updated contact information"
// @Success 200 {object} domain.Contact
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /contacts/{id} [put]
func (h *Handler) updateContact(c *gin.Context) {
	id := c.Param("id")
	var contact domain.Contact
	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.services.IContactService.UpdateContact(id, contact)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, contact)
}

// @Summary Delete contact
// @Description Delete a contact by ID
// @Tags contacts
// @Accept json
// @Produce json
// @Param id path string true "Contact ID"
// @Success 204 "No Content"
// @Failure 500 {object} map[string]interface{}
// @Router /contacts/{id} [delete]
func (h *Handler) deleteContact(c *gin.Context) {
	id := c.Param("id")
	err := h.services.IContactService.DeleteContact(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
