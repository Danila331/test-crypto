package main

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

// Автор: Danila Pschennikov
//
// В качестве количества ключей взят 1961 год — год первого полёта человека в космос.
// Источник: Юрий Гагарин совершил первый полёт в космос 12 апреля 1961 года.
// Диапазон ключей в тесте: от 1 до 1961.

type SafeMap struct {
	mu sync.Mutex
	m  map[int]int

	accessCount int
	insertCount int
}

func New() *SafeMap {
	return &SafeMap{
		m: make(map[int]int),
	}
}

// Access:
// 1. фиксирует обращение к ключу,
// 2. если ключа нет — создает его,
// 3. передает текущее значение в callback для изменения.
//
// Отдельной функции инкремента здесь нет.
func (s *SafeMap) Access(key int, fn func(v *int)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.accessCount++

	if _, exists := s.m[key]; !exists {
		s.m[key] = 0
		s.insertCount++
	}

	value := s.m[key]
	fn(&value)
	s.m[key] = value
}

func (s *SafeMap) Get(key int) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.m[key]
	return v, ok
}

func (s *SafeMap) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.m)
}

func (s *SafeMap) AccessCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.accessCount
}

func (s *SafeMap) InsertCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.insertCount
}
func TestSafeMap(t *testing.T) {
	const year = 1961

	sm := New()

	// Нужно 4 горутины, но итоговое значение по каждому ключу должно быть 3.
	// Поэтому формируем 3 полных набора ключей:
	// каждый ключ встретится ровно 3 раза суммарно.
	// Затем случайно распределяем эти обращения по 4 горутинам.
	var allKeys []int
	for repeat := 0; repeat < 3; repeat++ {
		for key := 1; key <= year; key++ {
			allKeys = append(allKeys, key)
		}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(allKeys), func(i, j int) {
		allKeys[i], allKeys[j] = allKeys[j], allKeys[i]
	})

	workers := 4
	buckets := make([][]int, workers)
	for i, key := range allKeys {
		buckets[i%workers] = append(buckets[i%workers], key)
	}

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		keys := buckets[i]

		go func(keys []int) {
			defer wg.Done()

			// Дополнительно перемешиваем локальный порядок,
			// чтобы не было последовательного обхода.
			localRand := rand.New(rand.NewSource(time.Now().UnixNano()))
			localRand.Shuffle(len(keys), func(i, j int) {
				keys[i], keys[j] = keys[j], keys[i]
			})

			for _, key := range keys {
				sm.Access(key, func(v *int) {
					*v++
				})
			}
		}(keys)
	}

	wg.Wait()

	if sm.Len() != year {
		t.Fatalf("unexpected map length: got %d, want %d", sm.Len(), year)
	}

	for key := 1; key <= year; key++ {
		v, ok := sm.Get(key)
		if !ok {
			t.Fatalf("key %d is missing", key)
		}
		if v != 3 {
			t.Fatalf("unexpected value for key %d: got %d, want 3", key, v)
		}
	}

	if sm.AccessCount() != year*3 {
		t.Fatalf("unexpected access count: got %d, want %d", sm.AccessCount(), year*3)
	}

	if sm.InsertCount() != year {
		t.Fatalf("unexpected insert count: got %d, want %d", sm.InsertCount(), year)
	}
}
