package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	vehicles = make(map[string]Vehicle)
	mu       sync.Mutex
)

// Seed initial data
func init() {
	id := uuid.New().String()
	vehicles[id] = Vehicle{
		ID:              id,
		Name:            "Nebula Cruiser Alpha",
		Status:          "Active",
		Altitude:        15000,
		PropulsionLevel: 85,
	}
}

func getVehicles(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()

	var list []Vehicle
	for _, v := range vehicles {
		list = append(list, v)
	}
	c.JSON(http.StatusOK, list)
}

func createVehicle(c *gin.Context) {
	var newVehicle Vehicle
	if err := c.ShouldBindJSON(&newVehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	newVehicle.ID = uuid.New().String()
	vehicles[newVehicle.ID] = newVehicle
	c.JSON(http.StatusCreated, newVehicle)
}

func updateVehicle(c *gin.Context) {
	id := c.Param("id")
	var updatedVehicle Vehicle

	if err := c.ShouldBindJSON(&updatedVehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := vehicles[id]; exists {
		updatedVehicle.ID = id
		vehicles[id] = updatedVehicle
		c.JSON(http.StatusOK, updatedVehicle)
	} else {
		c.JSON(http.StatusNotFound, gin.H{"message": "Vehicle not found"})
	}
}

func deleteVehicle(c *gin.Context) {
	id := c.Param("id")

	mu.Lock()
	defer mu.Unlock()

	if _, exists := vehicles[id]; exists {
		delete(vehicles, id)
		c.JSON(http.StatusOK, gin.H{"message": "Vehicle deleted"})
	} else {
		c.JSON(http.StatusNotFound, gin.H{"message": "Vehicle not found"})
	}
}
