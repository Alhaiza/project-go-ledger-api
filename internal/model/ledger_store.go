package model

// Interface implisit: tidak perlu menulis "implements" di struct mana pun
type BalanceStore interface {
	Save(acc *Account)
	FindByID(id string) (*Account, bool)
}

type MemoryBalanceStore struct {
	accounts map[string]*Account // map: pemetaan ID akun ke pointer Account
}

func NewMemoryBalanceStore() *MemoryBalanceStore {
	return &MemoryBalanceStore{
		accounts: make(map[string]*Account),
	}
}

// MemoryBalanceStore otomatis memenuhi BalanceStore karena punya Save dan FindByID
func (s *MemoryBalanceStore) Save(acc *Account) {
	s.accounts[acc.ID] = acc
}

func (s *MemoryBalanceStore) FindByID(id string) (*Account, bool) {
	acc, ok := s.accounts[id]
	return  acc, ok
}
