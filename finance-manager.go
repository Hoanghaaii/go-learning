package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Transaction struct {
	ID          int
	Type        string
	Amount      float64
	Category    string
	Description string
	Date        string
}

type FinanceManager struct {
	transactions []Transaction
	categories   []string
	nextID       int
}

func NewFinanceManager() *FinanceManager {
	return &FinanceManager{
		transactions: []Transaction{},
		categories:   []string{"Lương", "Đầu tư", "Ăn uống", "Đi lại", "Mua sắm", "Tiện ích"},
		nextID:       1,
	}
}

func (fm *FinanceManager) AddTransaction(transType string, amount float64, category, description string) error {
	if !validateTransactionType(transType) {
		return fmt.Errorf("loại giao dịch không hợp lệ: %s", transType)
	}
	normalizedCategory := strings.TrimSpace(strings.ToLower(category))
	isCategoryFound := false
	for _, cat := range fm.categories {
		if strings.ToLower(cat) == normalizedCategory {
			isCategoryFound = true
			break
		}
	}
	if !isCategoryFound {
		return fmt.Errorf("danh mục không tồn tại: %s", category)
	}
	newTransaction := Transaction{
		ID:          fm.nextID,
		Type:        transType,
		Amount:      amount,
		Category:    category,
		Description: description,
		Date:        getCurrentDate(),
	}
	fm.transactions = append(fm.transactions, newTransaction)
	fm.nextID++
	return nil
}

func (fm *FinanceManager) AddCategory(category string) error {
	trimmedCat := strings.TrimSpace(category)
	if trimmedCat == "" {
		return fmt.Errorf("tên danh mục không được rỗng")
	}
	normalizedNewCat := strings.ToLower(trimmedCat)
	for _, existingCat := range fm.categories {
		if strings.ToLower(existingCat) == normalizedNewCat {
			return fmt.Errorf("danh mục '%s' đã tồn tại", trimmedCat)
		}
	}
	fm.categories = append(fm.categories, trimmedCat)
	return nil
}

func (fm *FinanceManager) GetTransactions() []Transaction {
	return fm.transactions
}

func (fm *FinanceManager) GetCategories() []string {
	return fm.categories
}

func (fm *FinanceManager) GetTotalIncome() float64 {
	total := 0.0
	for _, t := range fm.transactions {
		if t.Type == "income" {
			total += t.Amount
		}
	}
	return total
}

func (fm *FinanceManager) GetTotalExpense() float64 {
	total := 0.0
	for _, t := range fm.transactions {
		if t.Type == "expense" {
			total += t.Amount
		}
	}
	return total
}

func (fm *FinanceManager) GetBalance() float64 {
	return fm.GetTotalIncome() - fm.GetTotalExpense()
}

func (fm *FinanceManager) GetCategoryStats() map[string]float64 {
	stats := make(map[string]float64)
	for _, t := range fm.transactions {
		if t.Type == "income" {
			stats[t.Category] += t.Amount
		} else {
			stats[t.Category] -= t.Amount
		}
	}
	return stats
}

func displayMainMenu() {
	fmt.Println("\n=== PERSONAL FINANCE MANAGER ===")
	fmt.Println("1. Thêm thu nhập")
	fmt.Println("2. Thêm chi tiêu")
	fmt.Println("3. Xem danh sách giao dịch")
	fmt.Println("4. Thêm danh mục")
	fmt.Println("5. Xem thống kê")
	fmt.Println("6. Xem số dư hiện tại")
	fmt.Println("0. Thoát")
	fmt.Print("Lựa chọn của bạn: ")
}

func readInput(prompt string) (string, error) {
	fmt.Print(prompt + ": ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return "", fmt.Errorf("input không được rỗng")
	}
	return input, nil
}

func readNumber(prompt string) (float64, error) {
	input, err := readInput(prompt)
	if err != nil {
		return 0, err
	}
	num, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, fmt.Errorf("số tiền không hợp lệ")
	}
	if num <= 0 {
		return 0, fmt.Errorf("số tiền phải lớn hơn 0")
	}
	return num, nil
}

func formatCurrency(amount float64) string {
	return fmt.Sprintf("%.0f VND", amount)
}

func validateTransactionType(transType string) bool {
	return transType == "income" || transType == "expense"
}

func getCurrentDate() string {
	return time.Now().Format("2006-01-02")
}

func handleTransaction(fm *FinanceManager, transType string) {
	transTypeVN := "thu nhập"
	if transType == "expense" {
		transTypeVN = "chi tiêu"
	}
	amount, err := readNumber(fmt.Sprintf("Nhập số tiền %s", transTypeVN))
	if err != nil {
		fmt.Printf("❌ Lỗi: %v\n", err)
		return
	}
	fmt.Println("chọn danh mục:")
	for i, cat := range fm.GetCategories() {
		fmt.Printf("%d. %s\n", i+1, cat)
	}

	categoryIndexStr, err := readInput("Nhập số: ")
	if err != nil {
		fmt.Printf("❌ Lỗi: %v\n", err)
		return
	}
	categoryIndex, err := strconv.Atoi(categoryIndexStr)
	if err != nil || categoryIndex < 1 || categoryIndex > len(fm.categories) {
		fmt.Println("lựa chọn danh mục không hợp lệ")
		return
	}

	category := fm.categories[categoryIndex-1]

	descriptionInput, _ := readInput("nhập mô tả (optional)")
	description := strings.TrimSpace(descriptionInput)
	err = fm.AddTransaction(transType, amount, category, description)
	if err != nil {
		fmt.Printf("❌ Lỗi: %v\n", err)
		return
	}
	fmt.Printf("✅ Đã thêm %s %s - %s\n", transTypeVN, formatCurrency(amount), category)
}

func displayTransactions(fm *FinanceManager) {
	fmt.Println("\n=== DANH SÁCH GIAO DỊCH ===")
	transactions := fm.GetTransactions()
	if len(transactions) == 0 {
		fmt.Println("Chưa có giao dịch nào.")
		return
	}

	fmt.Printf("%-5s| %-10s| %-15s| %-15s| %-25s| %s\n", "ID", "Loại", "Số tiền", "Danh mục", "Mô tả", "Ngày")
	fmt.Println(strings.Repeat("-", 80))
	for _, t := range transactions {
		sign := ""
		if t.Type == "expense" {
			sign = "-"
		}
		fmt.Printf("%-5d| %-10s| %-15s| %-15s| %-25s| %s\n", t.ID, t.Type, sign+formatCurrency(t.Amount), t.Category, t.Description, t.Date)
	}
}

func handleAddCategory(fm *FinanceManager) {
	cat, err := readInput("Nhập tên danh mục mới")
	if err != nil {
		fmt.Printf("❌ Lỗi: %v\n", err)
		return
	}
	err = fm.AddCategory(cat)
	if err != nil {
		fmt.Printf("❌ Lỗi: %v\n", err)
		return
	}
	fmt.Printf("✅ Add cate mới thành công: %s", cat)
}

func displayStats(fm *FinanceManager) {
	fmt.Println("\n=== THỐNG KÊ TÀI CHÍNH ===")
	fmt.Printf("Tổng thu nhập: %s\n", formatCurrency(fm.GetTotalIncome()))
	fmt.Printf("Tổng chi tiêu: %s\n", formatCurrency(fm.GetTotalExpense()))
	fmt.Printf("Số dư hiện tại: %s\n", formatCurrency(fm.GetBalance()))

	fmt.Println("\n=== THỐNG KÊ THEO DANH MỤC ===")
	stats := fm.GetCategoryStats()
	if len(stats) == 0 {
		fmt.Printf("❌ Lỗi: chưa có giao dịch để thống kê")
		return
	}
	for category, total := range stats {
		sign := ""
		if total < 0 {
			sign = "-"
		} else {
			sign = "+"
		}
		fmt.Printf("%-15s: %s%s\n", category, sign, formatCurrency(total))
	}
}

func displayBalance(fm *FinanceManager) {
	balance := fm.GetBalance()
	fmt.Printf("Số dư: %s", formatCurrency(balance))
}

func main() {
	fmt.Println("🚀 Bắt đầu ứng dụng Quản lý Tài chính Cá nhân...")
	fm := NewFinanceManager()
	reader := bufio.NewReader(os.Stdin)
	for {
		displayMainMenu()
		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("lỗi đọc input")
			continue
		}
		choice = strings.TrimSpace(choice)
		switch choice {
		case "1":
			handleTransaction(fm, "income")
		case "2":
			handleTransaction(fm, "expense")
		case "3":
			displayTransactions(fm)
		case "4":
			handleAddCategory(fm)
		case "5":
			displayStats(fm)
		case "6":
			displayBalance(fm)
		case "0":
			fmt.Println("👋 Tạm biệt!")
			return
		}
	}
}
