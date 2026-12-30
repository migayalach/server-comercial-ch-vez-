package services

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func DeleteCloudinaryImage(imageURL string) error {
	if imageURL == "" {
		return nil
	}

	publicID, err := extractPublicID(imageURL)
	if err != nil {
		return err
	}

	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return fmt.Errorf("Cloudinary credentials are not configured")
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	signature := generateCloudinarySignature(
		publicID,
		timestamp,
		apiSecret,
	)

	formData := url.Values{}
	formData.Set("public_id", publicID)
	formData.Set("timestamp", timestamp)
	formData.Set("api_key", apiKey)
	formData.Set("signature", signature)

	endpoint := fmt.Sprintf(
		"https://api.cloudinary.com/v1_1/%s/image/destroy",
		cloudName,
	)

	response, err := http.PostForm(endpoint, formData)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	var result struct {
		Result string `json:"result"`
		Error  struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Cloudinary error: %s", result.Error.Message)
	}

	if result.Result != "ok" && result.Result != "not found" {
		return fmt.Errorf("could not delete Cloudinary image: %s", result.Result)
	}

	return nil
}

func extractPublicID(imageURL string) (string, error) {
	parsedURL, err := url.Parse(imageURL)
	if err != nil {
		return "", err
	}

	parts := strings.Split(parsedURL.Path, "/upload/")

	if len(parts) != 2 {
		return "", fmt.Errorf("invalid Cloudinary image URL")
	}

	path := strings.TrimPrefix(parts[1], "/")

	segments := strings.Split(path, "/")

	if len(segments) > 0 && strings.HasPrefix(segments[0], "v") {
		if _, err := strconv.ParseInt(strings.TrimPrefix(segments[0], "v"), 10, 64); err == nil {
			segments = segments[1:]
		}
	}

	if len(segments) == 0 {
		return "", fmt.Errorf("invalid Cloudinary public_id")
	}

	publicID := strings.Join(segments, "/")

	extension := strings.LastIndex(publicID, ".")
	if extension != -1 {
		publicID = publicID[:extension]
	}

	return publicID, nil
}

func generateCloudinarySignature(
	publicID string,
	timestamp string,
	apiSecret string,
) string {
	data := fmt.Sprintf(
		"public_id=%s&timestamp=%s%s",
		publicID,
		timestamp,
		apiSecret,
	)

	hash := sha1.Sum([]byte(data))

	return hex.EncodeToString(hash[:])
}
