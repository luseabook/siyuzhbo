package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"live-commerce-tenant/pkg/database"
	"live-commerce-tenant/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ArticleCategory struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenant_id"`
	Name         string `json:"name"`
	SortOrder    int    `json:"sort_order"`
	Status       string `json:"status"`
	ArticleCount int    `json:"article_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type Article struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	CategoryID  string `json:"category_id"`
	CategoryName string `json:"category_name,omitempty"`
	Title       string `json:"title"`
	Cover       string `json:"cover"`
	Summary     string `json:"summary"`
	Content     string `json:"content"`
	Author      string `json:"author"`
	SortOrder   int    `json:"sort_order"`
	ViewCount   int    `json:"view_count"`
	Status      string `json:"status"`
	PublishedAt string `json:"published_at,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type ArticleCategoryFilter struct {
	Keyword string
	Status  string
	Page    int
	PerPage int
}

type ArticleFilter struct {
	CategoryID string
	Keyword    string
	Status     string
	StartDate  string
	EndDate    string
	Page       int
	PerPage    int
}

type ArticleStatistics struct {
	TotalArticles     int `json:"total_articles"`
	PublishedArticles int `json:"published_articles"`
	DraftArticles     int `json:"draft_articles"`
	OfflineArticles   int `json:"offline_articles"`
	TotalCategories   int `json:"total_categories"`
	TotalViewCount    int `json:"total_view_count"`
}

type contentStore struct {
	Articles   []Article         `json:"articles"`
	Categories []ArticleCategory `json:"article_categories"`
}

type ContentService struct {
	db  *database.PostgresPool
	log *logger.Logger
}

func NewContentService(db *database.PostgresPool, log *logger.Logger) *ContentService {
	return &ContentService{db: db, log: log}
}

func (s *ContentService) loadStore(ctx context.Context, tenantSchema string) (*contentStore, error) {
	query := fmt.Sprintf(`SELECT settings FROM %s.shop_configs WHERE id = 'default'`, tenantSchema)
	var settingsBytes []byte
	err := s.db.Pool().QueryRow(ctx, query).Scan(&settingsBytes)
	if err != nil {
		if err == pgx.ErrNoRows {
			return &contentStore{}, nil
		}
		return nil, err
	}

	if len(settingsBytes) == 0 {
		return &contentStore{}, nil
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(settingsBytes, &raw); err != nil {
		return nil, err
	}

	store := &contentStore{}
	if value, ok := raw["articles"]; ok && len(value) > 0 {
		if err := json.Unmarshal(value, &store.Articles); err != nil {
			return nil, err
		}
	}
	if value, ok := raw["article_categories"]; ok && len(value) > 0 {
		if err := json.Unmarshal(value, &store.Categories); err != nil {
			return nil, err
		}
	}

	return store, nil
}

func (s *ContentService) saveStore(ctx context.Context, tenantSchema string, store *contentStore) error {
	query := fmt.Sprintf(`SELECT settings FROM %s.shop_configs WHERE id = 'default'`, tenantSchema)
	var settingsBytes []byte
	settingsMap := map[string]interface{}{}

	err := s.db.Pool().QueryRow(ctx, query).Scan(&settingsBytes)
	if err == nil && len(settingsBytes) > 0 {
		_ = json.Unmarshal(settingsBytes, &settingsMap)
	} else if err != nil && err != pgx.ErrNoRows {
		return err
	}

	settingsMap["articles"] = store.Articles
	settingsMap["article_categories"] = store.Categories

	mergedSettings, err := json.Marshal(settingsMap)
	if err != nil {
		return err
	}

	updateQuery := fmt.Sprintf(`
		UPDATE %s.shop_configs
		SET settings = $1, updated_at = NOW()
		WHERE id = 'default'
	`, tenantSchema)

	result, err := s.db.Pool().Exec(ctx, updateQuery, mergedSettings)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s.shop_configs (id, settings, created_at, updated_at)
			VALUES ('default', $1, NOW(), NOW())
		`, tenantSchema)
		_, err = s.db.Pool().Exec(ctx, insertQuery, mergedSettings)
		if err != nil {
			return err
		}
	}

	return nil
}

func normalizePage(page, perPage int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	return page, perPage
}

func paginate[T any](items []T, page, perPage int) []T {
	start := (page - 1) * perPage
	if start >= len(items) {
		return []T{}
	}
	end := start + perPage
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func containsKeyword(values ...string) func(string) bool {
	lowered := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			lowered = append(lowered, strings.ToLower(value))
		}
	}
	return func(keyword string) bool {
		if keyword == "" {
			return true
		}
		keyword = strings.ToLower(keyword)
		for _, value := range lowered {
			if strings.Contains(value, keyword) {
				return true
			}
		}
		return false
	}
}

func (s *ContentService) ListCategories(ctx context.Context, tenantSchema string, filter ArticleCategoryFilter) ([]ArticleCategory, int, error) {
	page, perPage := normalizePage(filter.Page, filter.PerPage)
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, 0, err
	}

	articleCountMap := map[string]int{}
	for _, article := range store.Articles {
		articleCountMap[article.CategoryID]++
	}

	list := make([]ArticleCategory, 0, len(store.Categories))
	for _, category := range store.Categories {
		category.ArticleCount = articleCountMap[category.ID]
		if filter.Status != "" && category.Status != filter.Status {
			continue
		}
		if !containsKeyword(category.Name)(filter.Keyword) {
			continue
		}
		list = append(list, category)
	}

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].SortOrder == list[j].SortOrder {
			return list[i].CreatedAt > list[j].CreatedAt
		}
		return list[i].SortOrder < list[j].SortOrder
	})

	total := len(list)
	return paginate(list, page, perPage), total, nil
}

func (s *ContentService) GetAllCategories(ctx context.Context, tenantSchema string) ([]ArticleCategory, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	categories := make([]ArticleCategory, len(store.Categories))
	copy(categories, store.Categories)
	sort.SliceStable(categories, func(i, j int) bool {
		if categories[i].SortOrder == categories[j].SortOrder {
			return categories[i].CreatedAt > categories[j].CreatedAt
		}
		return categories[i].SortOrder < categories[j].SortOrder
	})
	return categories, nil
}

func (s *ContentService) GetCategory(ctx context.Context, tenantSchema, id string) (*ArticleCategory, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}
	for _, category := range store.Categories {
		if category.ID == id {
			result := category
			return &result, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (s *ContentService) CreateCategory(ctx context.Context, tenantSchema string, category *ArticleCategory) (*ArticleCategory, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	now := time.Now().Format(time.RFC3339)
	category.ID = uuid.New().String()
	category.TenantID = tenantSchema
	category.CreatedAt = now
	category.UpdatedAt = now
	category.ArticleCount = 0
	if category.Status == "" {
		category.Status = "enabled"
	}

	store.Categories = append(store.Categories, *category)
	if err := s.saveStore(ctx, tenantSchema, store); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *ContentService) UpdateCategory(ctx context.Context, tenantSchema, id string, update *ArticleCategory) (*ArticleCategory, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	for i := range store.Categories {
		if store.Categories[i].ID != id {
			continue
		}
		if update.Name != "" {
			store.Categories[i].Name = update.Name
		}
		store.Categories[i].SortOrder = update.SortOrder
		if update.Status != "" {
			store.Categories[i].Status = update.Status
		}
		store.Categories[i].UpdatedAt = time.Now().Format(time.RFC3339)
		result := store.Categories[i]
		if err := s.saveStore(ctx, tenantSchema, store); err != nil {
			return nil, err
		}
		return &result, nil
	}
	return nil, pgx.ErrNoRows
}

func (s *ContentService) DeleteCategory(ctx context.Context, tenantSchema, id string) error {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return err
	}

	found := false
	for _, article := range store.Articles {
		if article.CategoryID == id {
			return fmt.Errorf("分类下存在文章，无法删除")
		}
	}

	filtered := make([]ArticleCategory, 0, len(store.Categories))
	for _, category := range store.Categories {
		if category.ID == id {
			found = true
			continue
		}
		filtered = append(filtered, category)
	}
	if !found {
		return pgx.ErrNoRows
	}
	store.Categories = filtered
	return s.saveStore(ctx, tenantSchema, store)
}

func (s *ContentService) ListArticles(ctx context.Context, tenantSchema string, filter ArticleFilter) ([]Article, int, error) {
	page, perPage := normalizePage(filter.Page, filter.PerPage)
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, 0, err
	}

	categoryMap := map[string]string{}
	for _, category := range store.Categories {
		categoryMap[category.ID] = category.Name
	}

	list := make([]Article, 0, len(store.Articles))
	for _, article := range store.Articles {
		if filter.CategoryID != "" && article.CategoryID != filter.CategoryID {
			continue
		}
		if filter.Status != "" && article.Status != filter.Status {
			continue
		}
		if !containsKeyword(article.Title, article.Summary, article.Author)(filter.Keyword) {
			continue
		}
		article.CategoryName = categoryMap[article.CategoryID]
		list = append(list, article)
	}

	sort.SliceStable(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})

	total := len(list)
	return paginate(list, page, perPage), total, nil
}

func (s *ContentService) GetArticle(ctx context.Context, tenantSchema, id string) (*Article, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	categoryMap := map[string]string{}
	for _, category := range store.Categories {
		categoryMap[category.ID] = category.Name
	}

	for _, article := range store.Articles {
		if article.ID == id {
			article.CategoryName = categoryMap[article.CategoryID]
			result := article
			return &result, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (s *ContentService) CreateArticle(ctx context.Context, tenantSchema string, article *Article) (*Article, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	now := time.Now().Format(time.RFC3339)
	article.ID = uuid.New().String()
	article.TenantID = tenantSchema
	article.CreatedAt = now
	article.UpdatedAt = now
	if article.Status == "" {
		article.Status = "draft"
	}
	if article.Status == "published" {
		article.PublishedAt = now
	}
	store.Articles = append(store.Articles, *article)
	if err := s.saveStore(ctx, tenantSchema, store); err != nil {
		return nil, err
	}
	return article, nil
}

func (s *ContentService) UpdateArticle(ctx context.Context, tenantSchema, id string, update *Article) (*Article, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	for i := range store.Articles {
		if store.Articles[i].ID != id {
			continue
		}
		if update.CategoryID != "" {
			store.Articles[i].CategoryID = update.CategoryID
		}
		if update.Title != "" {
			store.Articles[i].Title = update.Title
		}
		store.Articles[i].Cover = update.Cover
		store.Articles[i].Summary = update.Summary
		if update.Content != "" {
			store.Articles[i].Content = update.Content
		}
		store.Articles[i].Author = update.Author
		store.Articles[i].SortOrder = update.SortOrder
		store.Articles[i].UpdatedAt = time.Now().Format(time.RFC3339)
		result := store.Articles[i]
		if err := s.saveStore(ctx, tenantSchema, store); err != nil {
			return nil, err
		}
		return &result, nil
	}
	return nil, pgx.ErrNoRows
}

func (s *ContentService) DeleteArticle(ctx context.Context, tenantSchema, id string) error {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return err
	}

	filtered := make([]Article, 0, len(store.Articles))
	for _, article := range store.Articles {
		if article.ID != id {
			filtered = append(filtered, article)
		}
	}
	store.Articles = filtered
	return s.saveStore(ctx, tenantSchema, store)
}

func (s *ContentService) UpdateArticleStatus(ctx context.Context, tenantSchema, id, status string) (*Article, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	for i := range store.Articles {
		if store.Articles[i].ID != id {
			continue
		}
		store.Articles[i].Status = status
		if status == "published" && store.Articles[i].PublishedAt == "" {
			store.Articles[i].PublishedAt = time.Now().Format(time.RFC3339)
		}
		store.Articles[i].UpdatedAt = time.Now().Format(time.RFC3339)
		result := store.Articles[i]
		if err := s.saveStore(ctx, tenantSchema, store); err != nil {
			return nil, err
		}
		return &result, nil
	}
	return nil, pgx.ErrNoRows
}

func (s *ContentService) GetArticleStatistics(ctx context.Context, tenantSchema string) (*ArticleStatistics, error) {
	store, err := s.loadStore(ctx, tenantSchema)
	if err != nil {
		return nil, err
	}

	stats := &ArticleStatistics{
		TotalArticles:   len(store.Articles),
		TotalCategories: len(store.Categories),
	}
	for _, article := range store.Articles {
		stats.TotalViewCount += article.ViewCount
		switch article.Status {
		case "published":
			stats.PublishedArticles++
		case "offline":
			stats.OfflineArticles++
		default:
			stats.DraftArticles++
		}
	}
	return stats, nil
}
