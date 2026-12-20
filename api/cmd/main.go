package main

import (
	"net/http"
	"os"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/adapters/rest"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/account"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/budget"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/investment"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/investmenttransaction"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/movement"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/user"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	logger := zap.Must(zap.NewDevelopment())
	dbPath, ok := os.LookupEnv("DB_PATH")
	if !ok {
		dbPath = "tracker.db"
	}
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to open database", zap.Error(err))
		os.Exit(1)
	}
	if err := db.AutoMigrate(&database.Account{}, &database.Movement{}, &database.Investment{}, &database.InvestmentTransaction{}, &database.Budget{}, &database.User{}); err != nil {
		logger.Fatal("failed to migrate database", zap.Error(err))
		os.Exit(1)
	}

	userRepo := database.NewUserRepository(db)
	migrateLegacyAccounts(db, userRepo, logger)
	accountRepo := database.NewAccountRepository(db)
	movementRepo := database.NewMovementRepository(db)
	investmentRepo := database.NewInvestmentRepository(db)
	investmentTransactionRepo := database.NewInvestmentTransactionRepository(db)
	budgetRepo := database.NewBudgetRepository(db)

	createAccount := account.NewCreateAccountUseCase(&accountRepo, logger)
	getAccount := account.NewGetAccountUseCase(&accountRepo, logger)
	listAccounts := account.NewListAccountsUseCase(&accountRepo, logger)
	updateAccount := account.NewUpdateAccountUseCase(&accountRepo, logger)
	deleteAccount := account.NewDeleteAccountUseCase(&accountRepo, logger)
	getAccountBalance := account.NewGetAccountBalanceUseCase(&accountRepo, &movementRepo, &investmentRepo, &investmentTransactionRepo, logger)

	createMovement := movement.NewCreateMovementUseCase(&movementRepo, logger)
	getMovement := movement.NewGetMovementUseCase(&movementRepo, logger)
	listMovements := movement.NewListMovementsUseCase(&movementRepo, logger)
	listMovementMonths := movement.NewListMovementMonthsUseCase(&accountRepo, &movementRepo, logger)
	listMovementsByMonth := movement.NewListMovementsByMonthUseCase(&accountRepo, &movementRepo, logger)
	updateMovement := movement.NewUpdateMovementUseCase(&movementRepo, logger)
	deleteMovement := movement.NewDeleteMovementUseCase(&movementRepo, logger)

	createInvestment := investment.NewCreateInvestmentUseCase(&investmentRepo, logger)
	getInvestment := investment.NewGetInvestmentUseCase(&investmentRepo, &investmentTransactionRepo, logger)
	listInvestments := investment.NewListInvestmentsUseCase(&investmentRepo, &investmentTransactionRepo, logger)
	updateInvestment := investment.NewUpdateInvestmentUseCase(&investmentRepo, logger)
	deleteInvestment := investment.NewDeleteInvestmentUseCase(&investmentRepo, logger)

	createInvestmentTransaction := investmenttransaction.NewCreateInvestmentTransactionUseCase(&investmentTransactionRepo, logger)
	getInvestmentTransaction := investmenttransaction.NewGetInvestmentTransactionUseCase(&investmentTransactionRepo, logger)
	listInvestmentTransactions := investmenttransaction.NewListInvestmentTransactionsUseCase(&investmentTransactionRepo, logger)
	updateInvestmentTransaction := investmenttransaction.NewUpdateInvestmentTransactionUseCase(&investmentTransactionRepo, logger)
	deleteInvestmentTransaction := investmenttransaction.NewDeleteInvestmentTransactionUseCase(&investmentTransactionRepo, logger)

	createBudget := budget.NewCreateBudgetUseCase(&budgetRepo, logger)
	getBudget := budget.NewGetBudgetUseCase(&budgetRepo, logger)
	listBudgets := budget.NewListBudgetsUseCase(&budgetRepo, logger)
	updateBudget := budget.NewUpdateBudgetUseCase(&budgetRepo, logger)
	deleteBudget := budget.NewDeleteBudgetUseCase(&budgetRepo, logger)

	registerUser := user.NewRegisterUserUseCase(&userRepo, &userRepo, logger)
	loginUser := user.NewLoginUserUseCase(&userRepo, logger)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me"
		logger.Warn("JWT_SECRET is not set, using the built-in development secret")
	}

	authHandler := rest.NewAuthHandler(&registerUser, &loginUser, jwtSecret, logger)
	accountHandler := rest.NewAccountHandler(&createAccount, &getAccount, &listAccounts, &updateAccount, &deleteAccount, &getAccountBalance, logger)
	movementHandler := rest.NewMovementHandler(&createMovement, &getMovement, &listMovements, &listMovementMonths, &listMovementsByMonth, &updateMovement, &deleteMovement, logger)
	investmentHandler := rest.NewInvestmentHandler(&createInvestment, &getInvestment, &listInvestments, &updateInvestment, &deleteInvestment, logger)
	investmentTransactionHandler := rest.NewInvestmentTransactionHandler(&createInvestmentTransaction, &getInvestmentTransaction, &listInvestmentTransactions, &updateInvestmentTransaction, &deleteInvestmentTransaction, logger)
	budgetHandler := rest.NewBudgetHandler(&createBudget, &getBudget, &listBudgets, &updateBudget, &deleteBudget, logger)

	addr := ":" + envOr("PORT", "8080")
	logger.Info("Server is listening", zap.String("port", addr))
	if err := http.ListenAndServe(addr,
		rest.NewRouter(authHandler, accountHandler, movementHandler, investmentHandler, investmentTransactionHandler, budgetHandler, jwtSecret)); err != nil {
		logger.Fatal("Server error", zap.Error(err))
	}
}
