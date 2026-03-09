package menu

import (
	"fmt"
	"sort"
)

type MenuManager struct {
	items  map[int]MenuItem
	nextID int
}

func NewMenuManager() *MenuManager {
	return &MenuManager{
		items:  make(map[int]MenuItem),
		nextID: 1,
	}
}

func (m *MenuManager) Add(name string, price float64, category string) error {
	if name == "" {
		return fmt.Errorf("ten mon khong duoc de trong")
	}
	if price <= 0 {
		return fmt.Errorf("gia tien phai lon hon 0")
	}

	m.items[m.nextID] = MenuItem{
		ID:       m.nextID,
		Name:     name,
		Price:    price,
		Category: category,
	}
	fmt.Printf("Da them mon: [%s] - %.0f VND\n", name, price)
	m.nextID++
	return nil
}

func (m *MenuManager) Delete(id int) error {
	item, exists := m.items[id]
	if !exists {
		return fmt.Errorf("khong tim thay mon co ID = %d", id)
	}

	delete(m.items, id)
	fmt.Printf("Da xoa mon: [%s]\n", item.Name)
	return nil
}

func (m *MenuManager) Update(id int, name string, price float64, category string) error {
	item, exists := m.items[id]
	if !exists {
		return fmt.Errorf("khong tim thay mon co ID = %d", id)
	}
	if name == "" {
		return fmt.Errorf("ten mon khong duoc de trong")
	}
	if price <= 0 {
		return fmt.Errorf("gia tien phai lon hon 0")
	}

	item.Name = name
	item.Price = price
	item.Category = category
	m.items[id] = item
	fmt.Printf("Da cap nhat mon ID %d: [%s] - %.0f VND\n", id, name, price)
	return nil
}

func (m *MenuManager) DisplayAll() {
	fmt.Println("\n------------------------------------------------------------")
	fmt.Println("                   MENU QUAN CAFE                          ")
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("| %-2s | %-20s | %-13s | %-12s |\n", "ID", "Ten Mon", "Gia (VND)", "Danh Muc")
	fmt.Println("------------------------------------------------------------")

	if len(m.items) == 0 {
		fmt.Println("| Chua co mon nao trong menu                               |")
	} else {
		keys := make([]int, 0, len(m.items))
		for k := range m.items {
			keys = append(keys, k)
		}
		sort.Ints(keys)

		for _, k := range keys {
			item := m.items[k]
			fmt.Printf("| %-2d | %-20s | %13.0f | %-12s |\n",
				item.ID, item.Name, item.Price, item.Category)
		}
	}

	fmt.Println("------------------------------------------------------------")
	fmt.Printf("Tong: %d mon\n\n", len(m.items))
}