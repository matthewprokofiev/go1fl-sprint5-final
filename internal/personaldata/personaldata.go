package personaldata

import "fmt"

type Personal struct {
	// TODO: добавить поля
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	// TODO: реализовать функцию
	form := `Имя: %s
Вес: %.2f кг.
Рост: %.2f м.`
	fmt.Printf(form+"\n", p.Name, p.Weight, p.Height)
}
