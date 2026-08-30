package services

import (
	"sync"
	"testing"
	"time"
)

// 1. UNIT TEST: Menguji fungsionalitas dasar (Simpan & Ambil)
func TestCacheSetAndGet(t *testing.T) {
	cache := NewCacheService()
	testAddress := "0x123"
	expectedBalance := 10.5

	cache.Set(testAddress, expectedBalance)
	balance, found := cache.Get(testAddress, 5*time.Second)

	if !found {
		t.Errorf("FAILED: Diharapkan data ditemukan, tapi ternyata hilang")
	}

	if balance != expectedBalance {
		t.Errorf("FAILED: Diharapkan saldo %f, tapi dapat %f", expectedBalance, balance)
	}
}

// 2. UNIT TEST: Menguji logika TTL (Kedaluwarsa)
func TestCacheExpiration(t *testing.T) {
	cache := NewCacheService()
	testAddress := "0x456"

	cache.Set(testAddress, 50.0)
	time.Sleep(2 * time.Millisecond)
	
	_, found := cache.Get(testAddress, 1*time.Millisecond)

	if found {
		t.Errorf("FAILED: Diharapkan data hilang (kedaluwarsa), tapi ternyata masih lolos terbaca!")
	}
}

// 3. BENCHMARK TEST: Mengukur kecepatan & efisiensi memori (Performance)
func BenchmarkCacheGet(b *testing.B) {
	cache := NewCacheService()
	testAddress := "0x789"
	cache.Set(testAddress, 100.0)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.Get(testAddress, 30*time.Second)
	}
}

// 4. CONCURRENCY TEST: Menguji ketahanan terhadap Race Condition (Serangan DDoS)
func TestCacheConcurrency(t *testing.T) {
	cache := NewCacheService()
	testAddress := "0xCHAOS"
	
	// Gunakan WaitGroup untuk menunggu semua Goroutine selesai
	var wg sync.WaitGroup
	
	// Luncurkan 1000 Goroutine secara bersamaan di memori yang sama!
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(val float64) {
			defer wg.Done()
			// Sebagian Goroutine menulis, sebagian membaca secara acak dan brutal
			if int(val)%2 == 0 {
				cache.Set(testAddress, val)
			} else {
				cache.Get(testAddress, 30*time.Second)
			}
		}(float64(i))
	}
	
	// Tunggu sampai 1000 serangan selesai
	wg.Wait()
	// Jika test ini tidak crash, berarti Mutex kita berkerja sempurna menjaga kestabilan memori.
}
