package player

// Player represents the player's resources
type Player struct {
	hearts int
	money  int
}

// NewPlayer creates a new player with starting resources
func NewPlayer() *Player {
	return &Player{
		hearts: 0,
		money:  150, // Starting money to build first towers
	}
}

// NewPlayerWithMoney creates a new player with specified starting money
func NewPlayerWithMoney(startMoney int) *Player {
	return &Player{
		hearts: 0,
		money:  startMoney,
	}
}

// Hearts returns the current number of hearts
func (p *Player) Hearts() int {
	return p.hearts
}

// Money returns the current amount of money
func (p *Player) Money() int {
	return p.money
}

// AddHeart increases hearts by 1
func (p *Player) AddHeart() {
	p.hearts++
}

// AddHearts increases hearts by n
func (p *Player) AddHearts(n int) {
	p.hearts += n
}

// AddMoney adds money to the player
func (p *Player) AddMoney(amount int) {
	p.money += amount
}

// CanAfford checks if the player can afford a cost
func (p *Player) CanAfford(cost int) bool {
	return p.money >= cost
}

// SpendMoney spends money if possible, returns true if successful
func (p *Player) SpendMoney(cost int) bool {
	if !p.CanAfford(cost) {
		return false
	}
	p.money -= cost
	return true
}

// IsAlive checks if the player is still alive (hearts must stay below threshold)
func (p *Player) IsAlive() bool {
	return p.hearts < 60
}
