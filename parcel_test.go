package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// Для тестов открываем файл БД
	db, err := sql.Open("sqlite", "tracker.db")
	// Проверяем ошибки при открытии БД. Используем require, так как при ошибке открытия тесты не имеют смысла
	require.NoError(t, err)
	// Создаем экхемпляры структур магазина и посылки
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// Освобождаем ресурсы, которые были задействованы при выполнении запроса к базе данных
	defer db.Close()
	// Добавляем новую посылку в БД, убеждаемся в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// Получаем только что добавленную посылку, убеждаемся в отсутствии ошибки
	gotParcel, err := store.Get(id)
	assert.NoError(t, err)
	// Проверяем на равенство полученных данных из базы созданной тестовой посылки parcel
	assert.Equal(t, id, gotParcel.Number)
	assert.Equal(t, parcel.Client, gotParcel.Client)
	assert.Equal(t, parcel.Status, gotParcel.Status)
	assert.Equal(t, parcel.Address, gotParcel.Address)
	assert.Equal(t, parcel.CreatedAt, gotParcel.CreatedAt)

	// Удаляем добавленную посылку, убеждаемся в отсутствии ошибки
	// Проверяем, что посылку больше нельзя получить из БД методом assert.Error
	err = store.Delete(id)
	assert.NoError(t, err)
	gotParcel, err = store.Get(id)
	assert.Error(t, err)

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// Для тестов открываем файл БД
	db, err := sql.Open("sqlite", "tracker.db")
	// Проверяем ошибки при открытии БД. Используем require, так как при ошибке открытия тесты не имеют смысла
	require.NoError(t, err)
	// Создаем экхемпляры структур магазина и посылки
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// Освобождаем ресурсы, которые были задействованы при выполнении запроса к базе данных
	defer db.Close()
	// Добавляем новую посылку в БД, убеждаемся в отсутствии ошибки и наличии идентификатора

	// Добавляем новую посылку в БД, убеждаемся в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// Обновдяем адрес, убеждаемся в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	assert.NoError(t, err)

	// Получаем только что добавленную посылку, убеждаемся в отсутствии ошибки
	gotParcel, err := store.Get(id)
	assert.NoError(t, err)
	// Проверяем на соответствие переданного нового адреса тому, что теперь в БД
	assert.Equal(t, newAddress, gotParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// Для тестов открываем файл БД
	db, err := sql.Open("sqlite", "tracker.db")
	// Проверяем ошибки при открытии БД. Используем require, так как при ошибке открытия тесты не имеют смысла
	require.NoError(t, err)
	// Создаем экхемпляры структур магазина и посылки
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// Также для обновления статуса понадобится экземпляр структуры NewParcelService
	service := NewParcelService(store)
	// Освобождаем ресурсы, которые были задействованы при выполнении запроса к базе данных
	defer db.Close()

	// Добавляем новую посылку в БД, убеждаемся в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// Обновляем статус, убеждаемся в отсутствии ошибки. Также запоминаем текущий статус посылки
	prevStatus := parcel.Status
	err = service.NextStatus(id)
	assert.NoError(t, err)

	// Получаем добавленную посылку и убеждаемся, что статус обновился. Сравниваем его с сохранённым prevStatus
	gotParcel, err := store.Get(id)
	assert.NoError(t, err)
	assert.NotEqual(t, prevStatus, gotParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// Для тестов открываем файл БД
	db, err := sql.Open("sqlite", "tracker.db")
	// Проверяем ошибки при открытии БД. Используем require, так как при ошибке открытия тесты не имеют смысла
	require.NoError(t, err)
	// Создаем экхемпляр структуры магазина
	store := NewParcelStore(db)
	// Освобождаем ресурсы, которые были задействованы при выполнении запроса к базе данных
	defer db.Close()
	// Тестовые посылки заносим в слайс
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	// Создаём мапу для идентификации посылок
	parcelMap := map[int]Parcel{}

	// Задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// Добавляем новые посылки в БД, убеждаемся в отсутствии ошибки и наличии идентификатора
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		assert.NoError(t, err)
		assert.Greater(t, id, 0)

		// Обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// Сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}
	// Получаем список посылок по идентификатору клиента, сохранённого в переменной client
	storedParcels, err := store.GetByClient(client)
	// Убеждаемся в отсутствии ошибки, а также в том, что количество полученных посылок совпадает с количеством добавленных
	assert.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))
	// Проверяем наличие полученных посылок в мапе, а также проверяем значения всех полей на соответствие тем, что были добавлены в БД
	for index, storedParcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		assert.Equal(t, parcelMap[storedParcel.Number], storedParcel)
		assert.Equal(t, storedParcel.Number, parcels[index].Number)
		assert.Equal(t, storedParcel.Client, parcels[index].Client)
		assert.Equal(t, storedParcel.Status, parcels[index].Status)
		assert.Equal(t, storedParcel.Address, parcels[index].Address)
		assert.Equal(t, storedParcel.CreatedAt, parcels[index].CreatedAt)
	}
}
