package database

import (
	"fmt"
	"log"
	"time"

	"github.com/aerodoge/go-EventContract/internal/config"
	"github.com/aerodoge/go-EventContract/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql db: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdle)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpen)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := db.AutoMigrate(
		// core
		&model.User{},
		&model.UserBalance{},
		&model.UserBalanceLog{},
		&model.UserReleaseFrozenBalanceLog{},
		&model.UserLoginNonce{},
		// positions & prices
		&model.Position{},
		&model.PriceSnapshot{},
		&model.PriceTarget{},
		// team
		&model.Admin{},
		&model.UserStatistics{},
		&model.TeamLevelParam{},
		&model.TeamPath{},
		&model.TeamRelation{},
		&model.DistributionHandleQueue{},
		// wallets
		&model.UserInsuranceWallet{},
		&model.UserInsuranceWalletLog{},
		&model.InsurancePool{},
		&model.InsurancePoolLog{},
		&model.UserPowerWallet{},
		&model.UserPowerWalletLog{},
		&model.UserInvestment{},
		// finance
		&model.CoinInfo{},
		&model.FinancingProduct{},
		&model.MemberFinancing{},
		&model.FlashSwapRecord{},
		&model.RechargeRecord{},
		&model.WithdrawRecord{},
		// content & config
		&model.Message{},
		&model.MessageCategory{},
		&model.DataDictionary{},
		&model.UploadFile{},
		&model.SlippageConfig{},
		&model.AIPredictionConfig{},
		&model.AIPredictionPrivilegePurchase{},
		&model.AIPredictionAPICall{},
		&model.PowerParams{},
		&model.PowerLevelParams{},
		&model.PowerReleaseParams{},
	); err != nil {
		return nil, fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database connected and migrated successfully")
	return &Database{DB: db}, nil
}

func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (d *Database) Transaction(fn func(*gorm.DB) error) error {
	return d.DB.Transaction(fn)
}
