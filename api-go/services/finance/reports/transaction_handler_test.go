package reports

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestCategorizeTransactionErrorsIdentifyMissingTransaction(t *testing.T) {
	const transactionID = "aab86ec5-043f-4430-adaa-9678c74f4088"
	for _, databaseFailure := range []bool{false, true} {
		name := "missing transaction"
		status := http.StatusNotFound
		if databaseFailure {
			name = "database failure"
			status = http.StatusInternalServerError
		}
		t.Run(name, func(t *testing.T) {
			database := newReportsTestDatabase(t)
			if databaseFailure {
				if err := database.Migrator().DropTable(&Transaction{}); err != nil {
					t.Fatal(err)
				}
			}
			handler := NewTransactionHandler(NewTransactionService(database))
			app := fiber.New()
			app.Post("/api/transactions/:transactionId/categorize", handler.categorizeTransaction)
			request := httptest.NewRequest(http.MethodPost, "/api/transactions/"+transactionID+"/categorize",
				strings.NewReader(`{"category":"Food","saveRule":false}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != status {
				t.Fatalf("status = %d, want %d", response.StatusCode, status)
			}
			if databaseFailure {
				return
			}
			var body struct {
				Code          string `json:"code"`
				TransactionID string `json:"transactionId"`
				Message       string `json:"message"`
			}
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Code != "TRANSACTION_NOT_FOUND" || body.TransactionID != transactionID ||
				!strings.Contains(body.Message, transactionID) {
				t.Fatalf("missing transaction diagnostic = %+v", body)
			}
		})
	}
}

func TestCategorizeTransactionResolvesUUIDCase(t *testing.T) {
	const lowerID = "7fac12ce-143a-4909-a82c-04cf7c1ed521"
	upperID := strings.ToUpper(lowerID)
	mixedID := "7FAC12ce-143a-4909-a82c-04cf7c1ed521"
	for _, tt := range []struct {
		name   string
		ids    []string
		wantID string
		status int
	}{
		{"unique case-insensitive match", []string{upperID}, upperID, http.StatusOK},
		{"exact match wins", []string{upperID, lowerID}, lowerID, http.StatusOK},
		{"ambiguous case-insensitive match", []string{upperID, mixedID}, "", http.StatusConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			database := newReportsTestDatabase(t)
			for _, id := range tt.ids {
				if err := database.Create(&Transaction{ID: id, MerchantKey: "COFFEE", NeedsReview: true}).Error; err != nil {
					t.Fatal(err)
				}
			}
			service := NewTransactionService(database)
			app := fiber.New()
			app.Post("/api/transactions/:transactionId/categorize", NewTransactionHandler(service).categorizeTransaction)
			request := httptest.NewRequest(http.MethodPost, "/api/transactions/"+lowerID+"/categorize",
				strings.NewReader(`{"category":"Food","saveRule":false}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.wantID != "" {
				var body TransactionResponse
				if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if body.TransactionID != tt.wantID || body.Category != "Food" || body.NeedsReview {
					t.Fatalf("unexpected categorized transaction: %+v", body)
				}
			}
			for _, id := range tt.ids {
				row, err := service.FetchTransactionByID(id)
				if err != nil {
					t.Fatal(err)
				}
				if id == tt.wantID {
					if row.Category != "Food" || row.NeedsReview {
						t.Fatalf("transaction %q was not categorized", id)
					}
				} else if row.Category != "" || !row.NeedsReview {
					t.Fatalf("transaction %q was unexpectedly categorized", id)
				}
			}
		})
	}
}

func TestCategorizeTransactionAutoApplyIsAtomic(t *testing.T) {
	const transactionID = "7fac12ce-143a-4909-a82c-04cf7c1ed521"
	storedID := strings.ToUpper(transactionID)
	for _, tt := range []struct {
		name   string
		status int
	}{
		{"saves and applies a rule", http.StatusOK},
		{"rolls back if updated row cannot be read", http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			database := newReportsTestDatabase(t)
			rows := []Transaction{
				{ID: storedID, MerchantKey: "COFFEE", Amount: -10, NeedsReview: true},
				{ID: "other", MerchantKey: "COFFEE", Amount: -15, NeedsReview: true},
			}
			if err := database.Create(&rows).Error; err != nil {
				t.Fatal(err)
			}
			if tt.status == http.StatusInternalServerError {
				if err := database.Exec(`
					CREATE TRIGGER hide_categorized_row AFTER UPDATE OF category ON transactions
					WHEN OLD.id <> 'other'
					BEGIN DELETE FROM transactions WHERE id = NEW.id; END
				`).Error; err != nil {
					t.Fatal(err)
				}
			}

			service := NewTransactionService(database)
			app := fiber.New()
			app.Post("/api/transactions/:transactionId/categorize", NewTransactionHandler(service).categorizeTransaction)
			request := httptest.NewRequest(http.MethodPost, "/api/transactions/"+transactionID+"/categorize",
				strings.NewReader(`{"category":"extra","saveRule":true,"ruleBehavior":"AutoApply","excludeFromCalculations":false,"isMonthlyRecurring":false}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}

			wantCategory, wantRules := "", 0
			if tt.status == http.StatusOK {
				wantCategory, wantRules = "extra", 1
				var body TransactionResponse
				if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if body.TransactionID != storedID || body.Category != wantCategory || body.NeedsReview || body.MerchantRuleBehavior != merchantRuleBehaviorAutoApply {
					t.Fatalf("unexpected categorized transaction: %+v", body)
				}
			}
			for _, original := range rows {
				row, err := service.FetchTransactionByID(original.ID)
				if err != nil {
					t.Fatalf("read %q after categorization: %v", original.ID, err)
				}
				if row.Category != wantCategory || row.NeedsReview != (wantCategory == "") {
					t.Fatalf("unexpected stored category or review state for %q", row.ID)
				}
			}
			var rules []CategoryRule
			if err := database.Find(&rules).Error; err != nil {
				t.Fatal(err)
			}
			if len(rules) != wantRules || (wantRules == 1 && (rules[0].MerchantKey != "COFFEE" || rules[0].Category != wantCategory || rules[0].Behavior != merchantRuleBehaviorAutoApply)) {
				t.Fatalf("unexpected saved rules: %+v", rules)
			}
		})
	}
}

func newSummaryTestApp(t *testing.T) (*gorm.DB, *fiber.App) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	sqlDB.SetMaxOpenConns(1)
	database, err := gorm.Open(sqlite.New(sqlite.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&Transaction{}); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	handler := NewTransactionHandler(NewTransactionService(database))
	app.Get("/summary", handler.getTransactionsSummary)
	return database, app
}

func TestTransactionsSummaryCountsTransactionsAndPreservesFilters(t *testing.T) {
	database, app := newSummaryTestApp(t)
	rows := []Transaction{
		{ID: "food-1", BookingDate: "2026-10-01", Amount: -10.25, Category: "Food"},
		{ID: "food-2", BookingDate: "2026-10-31", Amount: -19.75, Category: "Food"},
		{ID: "fuel", BookingDate: "2026-10-15", Amount: -5, Category: "Fuel"},
		{ID: "empty-1", BookingDate: "2026-10-15", Amount: -1},
		{ID: "empty-2", BookingDate: "2026-10-15", Amount: -1},
		{ID: "spaces", BookingDate: "2026-10-15", Amount: -3, Category: "   "},
		{ID: "null-1", BookingDate: "2026-10-15", Amount: -2},
		{ID: "null-2", BookingDate: "2026-10-15", Amount: -2},
		{ID: "uncategorized", BookingDate: "2026-10-15", Amount: -1, Category: "Uncategorized"},
		{ID: "excluded", BookingDate: "2026-10-15", Amount: -100, Category: "Food", ExcludeFromCalculations: true},
		{ID: "income", BookingDate: "2026-10-15", Amount: 100, Category: "Food"},
		{ID: "zero", BookingDate: "2026-10-15", Amount: 0, Category: "Food"},
		{ID: "before", BookingDate: "2026-09-30", Amount: -100, Category: "Food"},
		{ID: "after", BookingDate: "2026-11-01", Amount: -100, Category: "Food"},
	}
	if err := database.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Model(&Transaction{}).Where("id IN ?", []string{"null-1", "null-2"}).Update("category", nil).Error; err != nil {
		t.Fatal(err)
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/summary?from=2026-10-01&to=2026-10-31", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var summary SpendingSummaryResponse
	if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
		t.Fatal(err)
	}
	if summary.From == nil || *summary.From != "2026-10-01" || summary.To == nil || *summary.To != "2026-10-31" {
		t.Fatalf("unexpected date bounds: %+v", summary)
	}
	if summary.TotalSpent != 45 || summary.UncategorizedSpent != 10 {
		t.Fatalf("unexpected spending totals: %+v", summary)
	}
	want := []CategorySpendResponse{
		{Category: "Food", TotalSpent: 30, Transactions: 2, ShareOfSpent: 0.6667},
		{Category: "Uncategorized", TotalSpent: 10, Transactions: 6, ShareOfSpent: 0.2222},
		{Category: "Fuel", TotalSpent: 5, Transactions: 1, ShareOfSpent: 0.1111},
	}
	if !reflect.DeepEqual(summary.Categories, want) {
		t.Fatalf("categories = %+v, want %+v", summary.Categories, want)
	}
}

func TestTransactionsSummaryEmpty(t *testing.T) {
	_, app := newSummaryTestApp(t)
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/summary", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var summary SpendingSummaryResponse
	if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
		t.Fatal(err)
	}
	want := SpendingSummaryResponse{Categories: []CategorySpendResponse{}}
	if !reflect.DeepEqual(summary, want) {
		t.Fatalf("summary = %+v, want %+v", summary, want)
	}
}

func TestTransactionsSummaryErrors(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		dropTable bool
		status    int
	}{
		{"invalid from", "/summary?from=invalid", false, http.StatusBadRequest},
		{"invalid to", "/summary?to=invalid", false, http.StatusBadRequest},
		{"database failure", "/summary", true, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, app := newSummaryTestApp(t)
			if tt.dropTable {
				if err := database.Migrator().DropTable(&Transaction{}); err != nil {
					t.Fatal(err)
				}
			}
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tt.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.status)
			}
		})
	}
}
