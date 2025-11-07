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
		return 0, fmt.Errorf("ошибка метода добавления клиента в таблицу: %v", err)
	}
	// В переменную id сохраняем идентификатор последней добавленной посылеи
	id, err := res.LastInsertId()
	// Обрабатываем ошибку получения идентификатора
	if err != nil {
		return 0, fmt.Errorf("ошибка метода добавления ID клиента в таблицу: %v", err)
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
		return nil, fmt.Errorf("ошибка запроса из БД данных о клиенте по номеру: %v", err)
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
			return nil, fmt.Errorf("ошибка получения данных при сканировании из БД GetByClient: %v", err)
		}
		// Добавляем в res результат чтения
		res = append(res, parcel)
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
		return fmt.Errorf("ошибка обновления статуса посылки: %v", err)
	}
	// В случае успешного обновления возвращаем значение ошибки nil
	return nil
}

// Функцию SetAddress реализуем для обновления адреса по номеру посылки
func (s ParcelStore) SetAddress(number int, address string) error {
	// С помощью Get убеждаемся в наличии посылки, а также получаем её текущий статус
	currentStatus, err := s.Get(number)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка получения статуса посылки SetAddress: %v", err)
	}
	// Обновить статус можно только в случае текущего статуса registered
	if currentStatus.Status != ParcelStatusRegistered {
		fmt.Printf("адрес нельзя изменить: статус %s", currentStatus.Status)
		// Я возвращаю nil, так как в main прекращается дальнейшее выполнение алгоритма всей программы.
		// Также считаю, что в данном случае ошибок запроса к БД не происходит, ошибок чтения тоже
		return nil
	}
	// В переменную query присваиваем текст запроса
	query := `UPDATE parcel SET address = ? WHERE number = ?`
	// Выполняем запрос по number
	_, err = s.db.Exec(query, address, number)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка обновления адреса: %w", err)
	}
	// В случае успешного запроса возвращаем значение ошибки nil
	return nil
}

// Функцию Delete реализуем для удаления посылки по её номеру
func (s ParcelStore) Delete(number int) error {
	// С помощью Get убеждаемся в наличии посылки, а также получаем её текущий статус
	currentStatus, err := s.Get(number)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка получения статуса посылки Delete: %v", err)
	}
	// Удалить посылку можно только в случае текущего статуса registered
	if currentStatus.Status != ParcelStatusRegistered {
		fmt.Printf("посылку нельзя удалить: статус %s", currentStatus.Status)
		// Я возвращаю nil, так как в main прекращается дальнейшее выполнение алгоритма всей программы.
		// Также считаю, что в данном случае ошибок запроса к БД не происходит, ошибок чтения тоже
		return nil
	}
	// В переменную query присваиваем текст запроса
	query := `DELETE FROM parcel WHERE number = ?`
	// Выполняем запрос по number
	_, err = s.db.Exec(query, number)
	// Обрабатываем ошибку запроса
	if err != nil {
		return fmt.Errorf("ошибка удаления: %w", err)
	}
	// В случае успешного запроса возвращаем значение ошибки nil
	return nil
}
