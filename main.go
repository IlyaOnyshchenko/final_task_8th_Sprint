package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Константы для статусов посылки
const (
	ParcelStatusRegistered = "registered"
	ParcelStatusSent       = "sent"
	ParcelStatusDelivered  = "delivered"
)

// Структура посылки Parcel с полями
type Parcel struct {
	Number    int    // Номер посылки
	Client    int    // Идентификатор клиента
	Status    string // Статус посылки
	Address   string // Адрес получателя
	CreatedAt string // Время регистрации посылки
}

// Экземпляр структуры магазина
type ParcelService struct {
	store ParcelStore
}

// Функция создания сервиса регистрации посылок
func NewParcelService(store ParcelStore) ParcelService {
	return ParcelService{store: store}
}

// Функция регистрации посылки
func (s ParcelService) Register(client int, address string) (Parcel, error) {
	parcel := Parcel{
		Client:    client,
		Status:    ParcelStatusRegistered,
		Address:   address,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	// По переданным в функцию аргументам получаем идентификатор добавленной посылки из БД, обрабатываем ошибку запроса
	id, err := s.store.Add(parcel)
	if err != nil {
		return parcel, err
	}
	// Номер посылки будет равен автоинкрементированному номеру в БД
	parcel.Number = id

	fmt.Printf("Новая посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt)

	return parcel, nil
}

// Функция вывода посылок клиента
func (s ParcelService) PrintClientParcels(client int) error {
	// Получаем список посылок клиента по его идентификатору, обрабатываем ошибку запроса
	parcels, err := s.store.GetByClient(client)
	if err != nil {
		return err
	}
	// Выводим посылки
	fmt.Printf("Посылки клиента %d:\n", client)
	for _, parcel := range parcels {
		fmt.Printf("Посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s, статус %s\n",
			parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt, parcel.Status)
	}
	fmt.Println()

	return nil
}

// Функция передачи нового статуса посылки по её номеру
func (s ParcelService) NextStatus(number int) error {
	// Получаем посылку из БД, убеждаемся в её существовании, обрабатываем ошибку запроса в БД
	parcel, err := s.store.Get(number)
	if err != nil {
		return err
	}

	var nextStatus string
	switch parcel.Status {
	case ParcelStatusRegistered:
		nextStatus = ParcelStatusSent
	case ParcelStatusSent:
		nextStatus = ParcelStatusDelivered
	case ParcelStatusDelivered:
		return nil
	}

	fmt.Printf("У посылки № %d новый статус: %s\n", number, nextStatus)
	// Передаем новый статус функции обновления статуса посылки
	return s.store.SetStatus(number, nextStatus)
}

// Вспомогательная функция смены адреса посылки
func (s ParcelService) ChangeAddress(number int, address string) error {
	return s.store.SetAddress(number, address)
}

// Вспомогательная функция удаления посылки
func (s ParcelService) Delete(number int) error {
	return s.store.Delete(number)
}

func main() {
	// Открываем файл БД, обрабатываем ошибку её открытия
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		errPrint := fmt.Errorf("ошибка открытия базы данных %w", err)
		fmt.Println(errPrint)
		return
	}
	// Освобождаем ресурс БД отложенно, после окончания работы с ней
	defer db.Close()
	// Создаём экземпляры структур магазина и сервиса отправки посылок
	store := NewParcelStore(db)
	service := NewParcelService(store)

	// регистрация посылки
	client := 1
	address := "Псков, д. Пушкина, ул. Колотушкина, д. 5"
	p, err := service.Register(client, address)
	if err != nil {
		fmt.Println(err)
		return
	}

	// изменение адреса
	newAddress := "Саратов, д. Верхние Зори, ул. Козлова, д. 25"
	err = service.ChangeAddress(p.Number, newAddress)
	if err != nil {
		fmt.Println(err)
		return
	}

	// изменение статуса
	err = service.NextStatus(p.Number)
	if err != nil {
		fmt.Println(err)
		return
	}

	// вывод посылок клиента
	err = service.PrintClientParcels(client)
	if err != nil {
		fmt.Println(err)
		return
	}

	// попытка удаления отправленной посылки
	err = service.Delete(p.Number)
	if err != nil {
		fmt.Println(err)
		return
	}

	// вывод посылок клиента
	// предыдущая посылка не должна удалиться, т.к. её статус НЕ «зарегистрирована»
	err = service.PrintClientParcels(client)
	if err != nil {
		fmt.Println(err)
		return
	}

	// регистрация новой посылки
	p, err = service.Register(client, address)
	if err != nil {
		fmt.Println(err)
		return
	}

	// удаление новой посылки
	err = service.Delete(p.Number)
	if err != nil {
		fmt.Println(err)
		return
	}

	// вывод посылок клиента
	// здесь не должно быть последней посылки, т.к. она должна была успешно удалиться
	err = service.PrintClientParcels(client)
	if err != nil {
		fmt.Println(err)
		return
	}
}
