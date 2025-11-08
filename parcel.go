package main

import (
	"database/sql"
	"fmt"
)

// Создаём структуру для магазина покупок, полем для которого является база данных
type ParcelStore struct {
	db *sql.DB
}

// Пишем вспомогательную функцию для создания магазина
func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// Функция Add добавляет посылку по аргументу p, являющимся структурой Parcel, описанной в main
func (s ParcelStore) Add(p Parcel) (int, error) {
	// В переменную query присваиваем текст запроса
	query := `INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)`
	// В переменную res добавляем результат запроса с нужными нам полями
	res, err := s.db.Exec(query, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	// Обрабатываем ошибки при получении ответа на запрос
	if err != nil {
		return 0, fmt.Errorf("ошибка метода добавления клиента в таблицу: %w", err)
	}
	// В переменную id сохраняем идентификатор последней добавленной посылеи
	id, err := res.LastInsertId()
	// Обрабатываем ошибку получения идентификатора
	if err != nil {
		return 0, fmt.Errorf("ошибка метода добавления ID клиента в таблицу: %w", err)
	}
	// Возвращаем из функции id, преобразовав его в int, так как .LastInsertId() возвращает переменную типа int64 и значение ошибки nil
	return int(id), nil
}

// Функция Get получения информации о посылке по её номеру
func (s ParcelStore) Get(number int) (Parcel, error) {
	// В переменную query присваиваем текст запроса
	query := `SELECT number, client, status, address, created_at
	          FROM parcel WHERE number = ?`
	// Создаём переменную p типа структуры Parcel и получаем информацию о посылке, сразу присваивая её в p.
	// Используем QueryRow, так как ожидается не более одной строки в ответе
	var p Parcel
	err := s.db.QueryRow(query, number).Scan(
		&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt,
	)
	// Обрабатываем ошибку запроса
	if err != nil {
		return Parcel{}, fmt.Errorf("посылка не найдена: %w", err)
	}
	// Возвращаем из функции ошибку в виде структуры p и значение ошибки nil
	return p, nil
}

// Функция Get получения информации о посылке по идентификатору клиента
func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// В переменную query присваиваем текст запроса
	query := `SELECT number, client, status, address, created_at
	           FROM parcel WHERE client = ?`
	// В переменную rows присваиваем результат запроса к БД по идентификатору клиента
	rows, err := s.db.Query(query, client)
	// Обрабатываем ошибку запроса
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса из БД данных о клиенте по номеру: %w", err)
	}
	// Освобождаем ресурсы, которые были задействованы при выполнении запроса к базе данных
	defer rows.Close()
	// Выполняем чтение rows по строкам, заполняем срез Parcel данными из таблицы
	var res []Parcel
	for rows.Next() {
		parcel := Parcel{}
		err := rows.Scan(&parcel.Number, &parcel.Client, &parcel.Status, &parcel.Address, &parcel.CreatedAt)
		// Обрабатываем ошибку чтения
		if err != nil {
			return nil, fmt.Errorf("ошибка получения данных при сканировании из БД GetByClient: %w", err)
		}
		// Добавляем в res результат чтения
		res = append(res, parcel)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("наличие ошибок после чтения строк: %w", err)
	}
	// Возвращаем список посылок и значение ошибки nil
	return res, nil
}

// Функция Setstatus реализуем для обновления статуса в таблице parcel
func (s ParcelStore) SetStatus(number int, status string) error {
	// В переменную query присваиваем текст запроса
	query := `UPDATE parcel SET status = ? WHERE number = ?`
	// По данным номера посылки выполняем запрос к БД
	_, err := s.db.Exec(query, status, number)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка обновления статуса посылки: %w", err)
	}
	// В случае успешного обновления возвращаем значение ошибки nil
	return nil
}

// Функцию SetAddress реализуем для обновления адреса по номеру посылки
func (s ParcelStore) SetAddress(number int, address string) error {
	// В переменную query присваиваем текст запроса
	query := `UPDATE parcel SET address = ? WHERE number = ? AND status = ?`
	// Выполняем запрос по number
	_, err := s.db.Exec(query, address, number, ParcelStatusRegistered)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка обновления адреса: %w", err)
	}
	// В случае успешного запроса возвращаем значение ошибки nil
	return nil
}

// Функцию Delete реализуем для удаления посылки по её номеру
func (s ParcelStore) Delete(number int) error {
	// В переменную query присваиваем текст запроса
	query := `DELETE FROM parcel WHERE number = ? AND status = ?`
	// Выполняем запрос по number
	_, err := s.db.Exec(query, number, ParcelStatusRegistered)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка удаления: %w", err)
	}
	// В случае успешного запроса возвращаем значение ошибки nil
	return nil
}
