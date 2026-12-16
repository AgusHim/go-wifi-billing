package db

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/Agushim/go_wifi_billing/models"
)

// PostgresURLFromEnv uses an explicit URL, or builds one from the DB_ variables
// supplied by Docker Compose. Empty DB_HOST preserves the local SQLite fallback.
func PostgresURLFromEnv() (string, error) {
	if dsn := strings.TrimSpace(os.Getenv("POSTGRES_URL")); dsn != "" {
		return dsn, nil
	}
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	if host == "" {
		return "", nil
	}
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	if user == "" || password == "" || database == "" || port == "" {
		return "", errors.New("DB_USER, DB_PASSWORD, DB_NAME, dan DB_PORT wajib diisi saat DB_HOST diatur")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", fmt.Errorf("DB_PORT tidak valid: %s", port)
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + database,
		RawQuery: "sslmode=disable",
	}
	return u.String(), nil
}

func InitDB(postgresDsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	if postgresDsn != "" {
		dialector = postgres.Open(postgresDsn)
	} else {
		// fallback to sqlite
		dialector = sqlite.Open("test.db")
	}

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Enable UUID extension for PostgreSQL
	if postgresDsn != "" {
		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
			return nil, err
		}
	}

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	if db == nil {
		return errors.New("db is nil")
	}
	return db.AutoMigrate(
		&models.Coverage{},
		&models.Package{},
		&models.Role{},
		&models.Permission{},
		&models.User{},
		&models.RolePermission{},
		&models.UserPermissionOverride{},
		&models.AccessAuditLog{},
		&models.Odc{},
		&models.Odp{},
		&models.Router{},
		&models.RouterSnapshot{},
		&models.RouterInterfaceSnapshot{},
		&models.ServiceSessionSnapshot{},
		&models.RouterEventLog{},
		&models.RouterMetricAggregate{},
		&models.AlertRule{},
		&models.AlertEvent{},
		&models.AlertNotification{},
		&models.IncidentTicket{},
		&models.RouterImportBatch{},
		&models.RouterImportItem{},
		&models.NetworkPlan{},
		&models.VoucherBatch{},
		&models.Voucher{},
		&models.Subscription{},
		&models.SubscriptionRenewalHistory{},
		&models.ServiceAccount{},
		&models.ServiceStatusHistory{},
		&models.ReconciliationFinding{},
		&models.ProvisioningJob{},
		&models.ProvisioningLog{},
		&models.Bill{},
		&models.Payment{},
		&models.PaymentCallbackLog{},
		&models.BillingAutomationRun{},
		&models.Customer{},
		&models.Complain{},
		&models.WhatsAppTemplate{},
		&models.Expense{},
		&models.Setting{},
		&models.InventoryItem{},
		&models.InventoryLocation{},
		&models.InventoryStock{},
		&models.InventoryStockMovement{},
		&models.InventorySerialItem{},
		&models.Supplier{},
		&models.PurchaseOrder{},
		&models.PurchaseOrderItem{},
		&models.GoodsReceipt{},
		&models.GoodsReceiptItem{},
		&models.StockTransfer{},
		&models.StockTransferItem{},
		&models.MaterialUsage{},
		&models.MaterialUsageItem{},
		&models.CustomerAsset{},
		&models.NetworkAsset{},
		&models.StockOpname{},
		&models.StockOpnameItem{},
		&models.ChartOfAccount{},
		&models.AccountingJournal{},
		&models.AccountingJournalLine{},
		&models.AccountingPeriodLock{},
		&models.SupplierInvoice{},
		&models.SupplierPayment{},
		&models.Partner{},
		&models.PartnerMember{},
		&models.PartnerBandwidthService{},
		&models.PartnerBandwidthUsage{},
		&models.PartnerInventoryAllocation{},
		&models.PartnerInvoice{},
		&models.PartnerInvoiceLine{},
		&models.PartnerInvoiceStatusHistory{},
		&models.PartnerPayment{},
		&models.PartnerInvoiceNotification{},
		&models.LegalDocument{},
	)
}
