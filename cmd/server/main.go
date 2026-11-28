package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
)

type JobsRequest struct {
	Type    string  `form:"type" json:"type" binding:"required"`
	Payload Payload `json:"payload" binding:"required"`
}

type Payload struct {
	ReportsID string `json:"report_id" binding:"required"`
	Format    string `json:"format" binding:"required"`
}

type ResponseReq struct {
	JobsID    string    `json:"id"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	r := gin.Default()

	r.POST("/api/v1/jobs", func(c *gin.Context) {
		var req JobsRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		now := time.Now().UTC()

		jobsID := "jobs-" + uuid.NewString()

		reps := ResponseReq{
				JobsID: jobsID,
				Type: req.Type,
				Status: "PENDING",
				CreatedAt: now,
		}

		c.JSON(http.StatusCreated, gin.H{"data": reps})
	})

	r.Run(":8080")
}
