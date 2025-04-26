package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPredictionRequest_JSON(t *testing.T) {
	// Test JSON serialization
	req := PredictionRequest{Text: "test message"}
	data, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.Equal(t, `{"text":"test message"}`, string(data))

	// Test JSON deserialization
	var deserialized PredictionRequest
	err = json.Unmarshal([]byte(`{"text":"test message"}`), &deserialized)
	assert.NoError(t, err)
	assert.Equal(t, req, deserialized)

	// Test invalid JSON
	err = json.Unmarshal([]byte(`{"text":123}`), &deserialized)
	assert.Error(t, err)
}

func TestPredictionResponse_JSON(t *testing.T) {
	// Test JSON serialization
	resp := PredictionResponse{
		Text:       "test message",
		Prediction: "spam",
		Error:      "",
	}
	data, err := json.Marshal(resp)
	assert.NoError(t, err)
	assert.Equal(t, `{"text":"test message","prediction":"spam"}`, string(data))

	// Test JSON deserialization
	var deserialized PredictionResponse
	err = json.Unmarshal([]byte(`{"text":"test message","prediction":"spam"}`), &deserialized)
	assert.NoError(t, err)
	assert.Equal(t, resp, deserialized)

	// Test with error field
	errResp := PredictionResponse{
		Text:       "test message",
		Prediction: "",
		Error:      "prediction failed",
	}
	data, err = json.Marshal(errResp)
	assert.NoError(t, err)
	assert.Equal(t, `{"text":"test message","prediction":"","error":"prediction failed"}`, string(data))

	// Test invalid JSON
	err = json.Unmarshal([]byte(`{"text":"test message","prediction":123,"error":""}`), &deserialized)
	assert.Error(t, err)
}
