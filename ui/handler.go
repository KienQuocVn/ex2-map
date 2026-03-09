package ui

import (
	"bufio"
	"ex2-map/menu"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readFloat(prompt string) (float64, error) {
	input := readLine(prompt)
	return strconv.ParseFloat(input, 64)
}

func readInt(prompt string) (int, error) {
	input := readLine(prompt)
	return strconv.Atoi(input)
}

func showMenu() {
	fmt.Println("\n-----------------------------")
	fmt.Println("  COFFEE SHOP MANAGEMENT")
	fmt.Println("  (Su dung Map)")
	fmt.Println("-----------------------------")
	fmt.Println("  1. Them mon moi")
	fmt.Println("  2. Xoa mon")
	fmt.Println("  3. Sua mon")
	fmt.Println("  4. Xem toan bo menu")
	fmt.Println("  0. Thoat")
	fmt.Println("-----------------------------")
}

func handleAdd(m *menu.MenuManager) {
	fmt.Println("\n--- THEM MON MOI ---")
	name := readLine("Ten mon: ")
	price, err := readFloat("Gia (VND): ")
	if err != nil {
		fmt.Println("Gia khong hop le!")
		return
	}
	category := readLine("Danh muc (Coffee/Tea/Cake/Other): ")

	if err := m.Add(name, price, category); err != nil {
		fmt.Println("Loi:", err)
	}
}

func handleDelete(m *menu.MenuManager) {
	fmt.Println("\n--- XOA MON ---")
	m.DisplayAll()
	id, err := readInt("Nhap ID mon can xoa: ")
	if err != nil {
		fmt.Println("ID khong hop le!")
		return
	}
	if err := m.Delete(id); err != nil {
		fmt.Println("Loi:", err)
	}
}

func handleUpdate(m *menu.MenuManager) {
	fmt.Println("\n--- SUA MON ---")
	m.DisplayAll()
	id, err := readInt("Nhap ID mon can sua: ")
	if err != nil {
		fmt.Println("ID khong hop le!")
		return
	}
	name := readLine("Ten moi: ")
	price, err := readFloat("Gia moi (VND): ")
	if err != nil {
		fmt.Println("Gia khong hop le!")
		return
	}
	category := readLine("Danh muc moi: ")

	if err := m.Update(id, name, price, category); err != nil {
		fmt.Println("Loi:", err)
	}
}

func Run() {
	manager := menu.NewMenuManager()

	manager.Add("Ca Phe Den", 25000, "Coffee")
	manager.Add("Ca Phe Sua", 30000, "Coffee")
	manager.Add("Tra Dao", 35000, "Tea")
	manager.Add("Banh Croissant", 45000, "Cake")

	fmt.Println("Chao mung den Coffee Shop Management System!")

	for {
		showMenu()
		choice := readLine("Chon chuc nang: ")

		switch choice {
		case "1":
			handleAdd(manager)
		case "2":
			handleDelete(manager)
		case "3":
			handleUpdate(manager)
		case "4":
			manager.DisplayAll()
		case "0":
			fmt.Println("Tam biet!")
			return
		default:
			fmt.Println("Lua chon khong hop le, vui long thu lai!")
		}
	}
}