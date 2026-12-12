package cinevec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTP:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func (c *Client) authHeader(req *http.Request) {
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
}

func (c *Client) CheckExisting(refIDs []string) map[string]bool {
	out := make(map[string]bool)
	if len(refIDs) == 0 || c.BaseURL == "" {
		return out
	}
	body, _ := json.Marshal(map[string]any{"ref_ids": refIDs})
	req, err := http.NewRequest("POST", c.BaseURL+"/api/v1/imports/check", bytes.NewReader(body))
	if err != nil {
		return out
	}
	c.authHeader(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return out
	}
	var parsed struct {
		Existing map[string]any `json:"existing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err == nil {
		for id := range parsed.Existing {
			out[id] = true
		}
	}
	return out
}

type ImportMeta struct {
	RelativePath    string   `json:"relative_path"`
	DisplayName     string   `json:"display_name"`
	RefID           string   `json:"ref_id"`
	SourceURL       string   `json:"source_url"`
	Description     string   `json:"description,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	PluginID        string   `json:"plugin_id"`
	StoreOriginal   bool     `json:"store_original"`
	Vectorize       bool     `json:"vectorize"`
	ForceReimport   bool     `json:"force_reimport,omitempty"`
	DurationSeconds float64  `json:"duration_seconds,omitempty"`
}

func (c *Client) UploadImport(filePath string, meta ImportMeta) error {
	if c.BaseURL == "" {
		return fmt.Errorf("CINEVEC_API_URL 未配置")
	}
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	pr, pw := io.Pipe()
	defer pr.Close()
	writer := multipart.NewWriter(pw)
	go func() {
		defer pw.Close()
		defer writer.Close()
		meta.ForceReimport = true
		metaBytes, _ := json.Marshal([]ImportMeta{meta})
		_ = writer.WriteField("meta", string(metaBytes))
		part, err := writer.CreateFormFile("files", filepath.Base(meta.RelativePath))
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, f); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
	}()

	req, err := http.NewRequest("POST", c.BaseURL+"/api/v1/imports", pr)
	if err != nil {
		return err
	}
	c.authHeader(req)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("CineVec 导入失败 (%d): %s", resp.StatusCode, string(raw))
	}
	return nil
}

type SearchHit struct {
	AssetID     string  `json:"asset_id"`
	DisplayName string  `json:"display_name"`
	Kind        string  `json:"kind"`
	Score       float64 `json:"score"`
	TimeSeconds float64 `json:"time_seconds"`
	SourceURL   string  `json:"source_url"`
	Previews    []struct {
		Locator string `json:"locator"`
	} `json:"previews"`
}

func (c *Client) SearchText(endpoint string, query string, topN int) ([]SearchHit, error) {
	body, _ := json.Marshal(map[string]any{"query": query, "top_n": topN})
	req, err := http.NewRequest("POST", c.BaseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.authHeader(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("搜索失败 (%d): %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Items []SearchHit `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	return parsed.Items, nil
}

func (c *Client) SearchImage(endpoint string, imgBytes []byte, topN int) ([]SearchHit, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("top_n", fmt.Sprintf("%d", topN))
	part, err := w.CreateFormFile("image", "query.jpg")
	if err != nil {
		return nil, err
	}
	_, _ = part.Write(imgBytes)
	_ = w.Close()

	req, err := http.NewRequest("POST", c.BaseURL+endpoint, &buf)
	if err != nil {
		return nil, err
	}
	c.authHeader(req)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("图搜失败 (%d): %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Items []SearchHit `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	return parsed.Items, nil
}
