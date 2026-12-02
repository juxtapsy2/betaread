package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"betaread/backend/internal/domain"
	"betaread/backend/internal/service"
)

type fakeUploadService struct {
	uploads   map[uuid.UUID]domain.Upload
	created   domain.Upload
	createErr error
	imageData map[uuid.UUID][]byte
}

func (f *fakeUploadService) CreateUpload(_ context.Context, data []byte) (domain.Upload, error) {
	if f.createErr != nil {
		return domain.Upload{}, f.createErr
	}
	if f.created.ID == uuid.Nil {
		f.created = domain.Upload{
			ID:          uuid.New(),
			ContentType: "image/jpeg",
			ByteSize:    int64(len(data)),
			StorageKey:  "uploads/test.jpg",
			CreatedAt:   time.Now(),
		}
	}
	return f.created, nil
}

func (f *fakeUploadService) GetUploadImage(_ context.Context, id uuid.UUID) (domain.Upload, io.ReadCloser, error) {
	upload, ok := f.uploads[id]
	if !ok {
		return domain.Upload{}, nil, service.ErrNotFound
	}
	data := f.imageData[id]
	return upload, io.NopCloser(bytes.NewReader(data)), nil
}

type fakeAnalysisService struct {
	analyses  map[uuid.UUID]domain.AnalysisDetail
	list      []domain.Analysis
	beta      domain.Beta
	betaErr   error
	holdErr   error
	created   domain.Analysis
	createErr error
}

func (f *fakeAnalysisService) CreateAnalysis(_ context.Context, uploadID uuid.UUID) (domain.Analysis, error) {
	if f.createErr != nil {
		return domain.Analysis{}, f.createErr
	}
	if f.created.ID == uuid.Nil {
		f.created = domain.Analysis{
			ID:        uuid.New(),
			UploadID:  uploadID,
			Status:    domain.AnalysisStatusPending,
			CreatedAt: time.Now(),
		}
	}
	return f.created, nil
}

func (f *fakeAnalysisService) ListAnalyses(_ context.Context, _ int) ([]domain.Analysis, error) {
	return f.list, nil
}

func (f *fakeAnalysisService) GetAnalysisDetail(_ context.Context, id uuid.UUID) (domain.AnalysisDetail, error) {
	detail, ok := f.analyses[id]
	if !ok {
		return domain.AnalysisDetail{}, service.ErrNotFound
	}
	return detail, nil
}

func (f *fakeAnalysisService) GenerateBeta(_ context.Context, _, _ uuid.UUID) (domain.Beta, error) {
	if f.betaErr != nil {
		return domain.Beta{}, f.betaErr
	}
	return f.beta, nil
}

func (f *fakeAnalysisService) ConfirmBeta(_ context.Context, _ uuid.UUID, confirmed bool) (domain.Beta, error) {
	if f.betaErr != nil {
		return domain.Beta{}, f.betaErr
	}
	beta := f.beta
	beta.Confirmed = confirmed
	return beta, nil
}

func (f *fakeAnalysisService) AddHold(_ context.Context, _ uuid.UUID, _ service.BBox, groupID uuid.UUID) (domain.Hold, error) {
	if f.holdErr != nil {
		return domain.Hold{}, f.holdErr
	}
	return domain.Hold{
		ID:           uuid.New(),
		ColorGroupID: &groupID,
		Source:       domain.HoldSourceUser,
		CreatedAt:    time.Now(),
	}, nil
}

func (f *fakeAnalysisService) UpdateHoldGroup(_ context.Context, _, _, groupID uuid.UUID) (domain.Hold, error) {
	if f.holdErr != nil {
		return domain.Hold{}, f.holdErr
	}
	return domain.Hold{ID: uuid.New(), ColorGroupID: &groupID, Source: domain.HoldSourceAI, CreatedAt: time.Now()}, nil
}

func (f *fakeAnalysisService) DeleteHold(_ context.Context, _, _ uuid.UUID) error {
	return f.holdErr
}

func testRouter(uploads *fakeUploadService, analyses *fakeAnalysisService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return NewRouter(
		NewHealth(pingerFunc(func(context.Context) error { return nil }), "test"),
		NewUploads(uploads, 1024*1024),
		NewAnalyses(analyses),
		nil,
	)
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body struct {
		Error errorBody `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return body.Error
}

func TestCreateUploadRequiresImageField(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/uploads", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := decodeError(t, rec).Code; got != "invalid_argument" {
		t.Errorf("code = %q", got)
	}
}

func TestCreateUploadReturnsCreated(t *testing.T) {
	fake := &fakeUploadService{}
	router := testRouter(fake, &fakeAnalysisService{})

	var body bytes.Buffer
	writer := multipartWriter(&body, "image", "wall.jpg", []byte{0xFF, 0xD8, 0xFF, 0xE0})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/uploads", &body)
	req.Header.Set("Content-Type", writer)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created uploadResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.ID != fake.created.ID {
		t.Errorf("id = %s, want %s", created.ID, fake.created.ID)
	}
	if created.ContentType != "image/jpeg" {
		t.Errorf("content_type = %q", created.ContentType)
	}
}

func TestGetUploadImageStreamsStoredImage(t *testing.T) {
	id := uuid.New()
	imageBytes := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	fake := &fakeUploadService{
		uploads: map[uuid.UUID]domain.Upload{
			id: {ID: id, ContentType: "image/jpeg", ByteSize: int64(len(imageBytes)), StorageKey: "k"},
		},
		imageData: map[uuid.UUID][]byte{id: imageBytes},
	}
	router := testRouter(fake, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/uploads/"+id.String()+"/image", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Errorf("Content-Type = %q", got)
	}
	if !bytes.Equal(rec.Body.Bytes(), imageBytes) {
		t.Errorf("body mismatch")
	}
}

func TestGetUploadImageReturnsNotFound(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/uploads/"+uuid.NewString()+"/image", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateAnalysisValidatesBody(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateAnalysisReturnsPending(t *testing.T) {
	fake := &fakeAnalysisService{}
	router := testRouter(&fakeUploadService{}, fake)
	uploadID := uuid.New()

	payload, _ := json.Marshal(map[string]string{"upload_id": uploadID.String()})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var summary analysisSummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if summary.Status != domain.AnalysisStatusPending {
		t.Errorf("status = %q", summary.Status)
	}
	if summary.UploadID != uploadID {
		t.Errorf("upload_id = %s", summary.UploadID)
	}
}

func TestGetAnalysisReturnsDetailWithCountsAndNullBeta(t *testing.T) {
	analysisID := uuid.New()
	uploadID := uuid.New()
	groupID := uuid.New()
	holdID := uuid.New()
	conf := 0.8
	now := time.Now()

	fake := &fakeAnalysisService{
		analyses: map[uuid.UUID]domain.AnalysisDetail{
			analysisID: {
				Analysis: domain.Analysis{
					ID: analysisID, UploadID: uploadID,
					Status: domain.AnalysisStatusCompleted,
					Width:  ptrInt(800), Height: ptrInt(600),
					CreatedAt: now, CompletedAt: &now,
				},
				ColorGroups: []domain.ColorGroup{
					{ID: groupID, AnalysisID: analysisID, Position: 0, R: 10, G: 20, B: 30, Label: "blue"},
				},
				Holds: []domain.Hold{
					{ID: holdID, AnalysisID: analysisID, ColorGroupID: &groupID,
						X: 0.1, Y: 0.2, W: 0.05, H: 0.04,
						R: 10, G: 20, B: 30, Confidence: &conf, Source: domain.HoldSourceAI, CreatedAt: now},
				},
			},
		},
	}
	router := testRouter(&fakeUploadService{}, fake)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analyses/"+analysisID.String(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var detail struct {
		Status      string `json:"status"`
		ImageURL    string `json:"image_url"`
		Width       *int   `json:"width"`
		ColorGroups []struct {
			ID        uuid.UUID `json:"id"`
			HoldCount int       `json:"hold_count"`
		} `json:"color_groups"`
		Holds []struct {
			BBox struct{ X, Y, W, H float64 } `json:"bbox"`
		} `json:"holds"`
		Beta json.RawMessage `json:"beta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if detail.Status != "completed" {
		t.Errorf("status = %q", detail.Status)
	}
	wantURL := "/api/v1/uploads/" + uploadID.String() + "/image"
	if detail.ImageURL != wantURL {
		t.Errorf("image_url = %q, want %q", detail.ImageURL, wantURL)
	}
	if len(detail.ColorGroups) != 1 || detail.ColorGroups[0].HoldCount != 1 {
		t.Errorf("color_groups = %+v", detail.ColorGroups)
	}
	if len(detail.Holds) != 1 || detail.Holds[0].BBox.X != 0.1 {
		t.Errorf("holds = %+v", detail.Holds)
	}
	if string(detail.Beta) != "null" {
		t.Errorf("beta = %s, want null", detail.Beta)
	}
}

func TestGenerateBetaMapsConflict(t *testing.T) {
	fake := &fakeAnalysisService{betaErr: service.ErrConflict}
	router := testRouter(&fakeUploadService{}, fake)
	analysisID := uuid.New()
	groupID := uuid.New()

	payload, _ := json.Marshal(map[string]string{"color_group_id": groupID.String()})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses/"+analysisID.String()+"/beta", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec).Code; got != "conflict" {
		t.Errorf("code = %q", got)
	}
}

func TestGenerateBetaReturnsSteps(t *testing.T) {
	analysisID := uuid.New()
	groupID := uuid.New()
	holdID := uuid.New()
	fake := &fakeAnalysisService{
		beta: domain.Beta{
			ID: uuid.New(), AnalysisID: analysisID,
			OverallConfidence: 0.75,
			Notes:             []string{"heuristic suggestion"},
			Steps:             []domain.BetaStep{{Position: 1, HoldID: holdID, Confidence: 0.8}},
		},
	}
	router := testRouter(&fakeUploadService{}, fake)

	payload, _ := json.Marshal(map[string]string{"color_group_id": groupID.String()})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses/"+analysisID.String()+"/beta", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var beta betaResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &beta); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(beta.Steps) != 1 || beta.Steps[0].HoldID != holdID {
		t.Errorf("steps = %+v", beta.Steps)
	}
	if beta.OverallConfidence != 0.75 {
		t.Errorf("confidence = %v", beta.OverallConfidence)
	}
}

func TestConfirmBetaRequiresConfirmedField(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/analyses/"+uuid.NewString()+"/beta", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAddHoldReturnsCreated(t *testing.T) {
	fake := &fakeAnalysisService{}
	router := testRouter(&fakeUploadService{}, fake)
	analysisID := uuid.New()
	groupID := uuid.New()

	payload, _ := json.Marshal(map[string]any{
		"x": 0.5, "y": 0.5, "w": 0.1, "h": 0.1,
		"color_group_id": groupID.String(),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses/"+analysisID.String()+"/holds", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var hold holdResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &hold); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if hold.Source != domain.HoldSourceUser {
		t.Errorf("source = %q", hold.Source)
	}
	if hold.Confidence != nil {
		t.Errorf("confidence = %v, want nil for user holds", *hold.Confidence)
	}
}

func TestAddHoldRejectsOutOfRangeBBox(t *testing.T) {
	fake := &fakeAnalysisService{holdErr: service.ErrInvalid}
	router := testRouter(&fakeUploadService{}, fake)
	groupID := uuid.New()

	payload, _ := json.Marshal(map[string]any{
		"x": 0.9, "y": 0.9, "w": 0.5, "h": 0.5,
		"color_group_id": groupID.String(),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses/"+uuid.NewString()+"/holds", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteHoldReturnsNoContent(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/analyses/"+uuid.NewString()+"/holds/"+uuid.NewString(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteHoldReturnsNotFound(t *testing.T) {
	fake := &fakeAnalysisService{holdErr: service.ErrNotFound}
	router := testRouter(&fakeUploadService{}, fake)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/analyses/"+uuid.NewString()+"/holds/"+uuid.NewString(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetAnalysisRejectsInvalidUUID(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analyses/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestListAnalysesRejectsInvalidLimit(t *testing.T) {
	router := testRouter(&fakeUploadService{}, &fakeAnalysisService{})

	for _, limit := range []string{"0", "500", "abc"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/analyses?limit="+limit, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("limit=%s status = %d, want 400", limit, rec.Code)
		}
	}
}

func TestListAnalysesReturnsItems(t *testing.T) {
	analysisID := uuid.New()
	fake := &fakeAnalysisService{
		list: []domain.Analysis{{
			ID: analysisID, UploadID: uuid.New(),
			Status: domain.AnalysisStatusCompleted, CreatedAt: time.Now(),
		}},
	}
	router := testRouter(&fakeUploadService{}, fake)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analyses?limit=5", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Items []analysisSummaryResponse `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0].ID != analysisID {
		t.Errorf("items = %+v", body.Items)
	}
}

func TestWriteServiceErrorMapsUnknownToInternal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	writeServiceError(c, errors.New("boom"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := decodeError(t, rec).Code; got != "internal" {
		t.Errorf("code = %q", got)
	}
}

func ptrInt(v int) *int { return &v }
