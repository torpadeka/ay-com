package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/util"
)

// PredictSpam forwards spam prediction requests to spaym-detection
// @Summary Predict if text is spam
// @Description Forwards the text to the spaym-detection microservice for spam prediction
// @Tags spam
// @Accept json
// @Produce json
// @Param request body model.PredictionRequest true "Text to predict"
// @Success 200 {object} model.PredictionResponse
// @Failure 400 {object} map[string]string "error: Invalid request payload"
// @Failure 500 {object} map[string]string "error: Internal server error or communication failure"
// @Router /api/predict_spam [post]
func PredictSpam(config model.Config, logger model.Logger, httpClient model.HTTPClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.PredictionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			logger.Printf("Invalid request body: %v", err)
			respondWithError(c, http.StatusBadRequest, "Invalid request body")
			return
		}

		if req.Text == "" || len(strings.Fields(req.Text)) < 2 {
			logger.Println("Text must contain at least 2 words")
			respondWithError(c, http.StatusBadRequest, "Text must contain at least 2 words")
			return
		}

		body, err := json.Marshal(req)
		if err != nil {
			logger.Printf("Failed to marshal request: %v", err)
			respondWithError(c, http.StatusInternalServerError, "Internal server error")
			return
		}

		httpReq, err := http.NewRequest(http.MethodPost, config.SpaymDetectionURL+"/predict_spam", bytes.NewBuffer(body))
		if err != nil {
			logger.Printf("Failed to create request: %v", err)
			respondWithError(c, http.StatusInternalServerError, "Internal server error")
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := httpClient.Do(httpReq)
		if err != nil {
			logger.Printf("Failed to contact Spaym Detection: %v", err)
			respondWithError(c, http.StatusInternalServerError, "Failed to contact prediction service")
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			logger.Printf("Spaym Detection returned status: %d", resp.StatusCode)
			var spaymErr model.PredictionResponse
			if err := json.NewDecoder(resp.Body).Decode(&spaymErr); err == nil && spaymErr.Error != "" {
				respondWithError(c, resp.StatusCode, spaymErr.Error)
			} else {
				respondWithError(c, resp.StatusCode, "Prediction service error")
			}
			return
		}

		var prediction model.PredictionResponse
		if err := json.NewDecoder(resp.Body).Decode(&prediction); err != nil {
			logger.Printf("Failed to decode Spaym Detection response: %v", err)
			respondWithError(c, http.StatusInternalServerError, "Invalid response from prediction service")
			return
		}

		prediction.Text = util.Truncate(prediction.Text, 50)
		c.JSON(http.StatusOK, prediction)
		logger.Printf("Successfully processed predict_spam for text: %s", prediction.Text)
	}
}
