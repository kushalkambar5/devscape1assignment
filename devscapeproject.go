package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

type Card struct {
	Suit  string
	Rank  string
	Value int
}

func (c Card) String() string {
	return fmt.Sprintf("%s%s", c.Rank, c.Suit)
}

type Deck struct {
	Cards []Card
}

func NewDeck() *Deck {
	suits := []string{"♠", "♥", "♦", "♣"}
	ranks := []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	values := map[string]int{
		"A": 11, "2": 2, "3": 3, "4": 4, "5": 5,
		"6": 6, "7": 7, "8": 8, "9": 9, "10": 10,
		"J": 10, "Q": 10, "K": 10,
	}

	deck := &Deck{}
	for _, suit := range suits {
		for _, rank := range ranks {
			deck.Cards = append(deck.Cards, Card{Suit: suit, Rank: rank, Value: values[rank]})
		}
	}
	return deck
}

func (d *Deck) Shuffle() {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(d.Cards), func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})
}

func (d *Deck) Deal() Card {
	card := d.Cards[0]
	d.Cards = d.Cards[1:]
	return card
}

type HandHolder interface {
	AddCard(card Card)
	Score() int
	ShowHand() string
	Name() string
}

type Hand struct {
	Cards []Card
}

func (h *Hand) AddCard(card Card) {
	h.Cards = append(h.Cards, card)
}

func (h *Hand) Score() int {
	total := 0
	aces := 0
	for _, c := range h.Cards {
		total += c.Value
		if c.Rank == "A" {
			aces++
		}
	}
	for total > 21 && aces > 0 {
		total -= 10
		aces--
	}
	return total
}

func (h *Hand) ShowHand() string {
	parts := make([]string, len(h.Cards))
	for i, c := range h.Cards {
		parts[i] = c.String()
	}
	return strings.Join(parts, "  ")
}

type Player struct {
	hand Hand
	name string
}

func NewPlayer(name string) *Player {
	return &Player{name: name}
}

func (p *Player) AddCard(card Card)  { p.hand.AddCard(card) }
func (p *Player) Score() int         { return p.hand.Score() }
func (p *Player) ShowHand() string   { return p.hand.ShowHand() }
func (p *Player) Name() string       { return p.name }

type Dealer struct {
	hand Hand
}

func (d *Dealer) AddCard(card Card) { d.hand.AddCard(card) }
func (d *Dealer) Score() int        { return d.hand.Score() }
func (d *Dealer) ShowHand() string  { return d.hand.ShowHand() }
func (d *Dealer) Name() string      { return "Dealer" }

func (d *Dealer) ShowVisible() string {
	if len(d.hand.Cards) == 0 {
		return ""
	}
	return fmt.Sprintf("%s  [hidden]", d.hand.Cards[0].String())
}

func (d *Dealer) PlayTurn(deck *Deck) {
	for d.Score() < 17 {
		d.AddCard(deck.Deal())
	}
}

func printDivider() {
	fmt.Println(strings.Repeat("─", 45))
}

func showState(player HandHolder, dealer *Dealer, revealDealer bool) {
	printDivider()
	if revealDealer {
		fmt.Printf("  %s: %s  (score: %d)\n", dealer.Name(), dealer.ShowHand(), dealer.Score())
	} else {
		fmt.Printf("  %s: %s\n", dealer.Name(), dealer.ShowVisible())
	}
	fmt.Printf("  %s: %s  (score: %d)\n", player.Name(), player.ShowHand(), player.Score())
	printDivider()
}

func evaluate(player HandHolder, dealer *Dealer) string {
	ps, ds := player.Score(), dealer.Score()

	switch {
	case ps > 21:
		return "You busted! Dealer wins."
	case ds > 21:
		return "Dealer busted! You win!"
	case ps > ds:
		return "You win!"
	case ds > ps:
		return "Dealer wins."
	default:
		return "It's a draw!"
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("BLACKJACK")
	fmt.Print("Enter your name: ")
	nameInput, _ := reader.ReadString('\n')
	playerName := strings.TrimSpace(nameInput)
	if playerName == "" {
		playerName = "Player"
	}

	for {
		deck := NewDeck()
		deck.Shuffle()

		player := NewPlayer(playerName)
		dealer := &Dealer{}

		player.AddCard(deck.Deal())
		dealer.AddCard(deck.Deal())
		player.AddCard(deck.Deal())
		dealer.AddCard(deck.Deal())

		fmt.Printf("\nCards dealt! Let's play, %s.\n", player.Name())
		showState(player, dealer, false)

		if player.Score() == 21 {
			fmt.Println("Blackjack!")
			showState(player, dealer, true)
			dealer.PlayTurn(deck)
			fmt.Println("\n" + evaluate(player, dealer))
		} else {
		playerTurn:
			for {
				fmt.Print("\nHit or stand? ")
				input, _ := reader.ReadString('\n')
				move := strings.ToLower(strings.TrimSpace(input))

				switch move {
				case "h", "hit":
					card := deck.Deal()
					player.AddCard(card)
					fmt.Printf("Drew: %s\n", card)
					showState(player, dealer, false)

					if player.Score() > 21 {
						fmt.Println(evaluate(player, dealer))
						break playerTurn
					}
					if player.Score() == 21 {
						break playerTurn
					}

				case "s", "stand":
					break playerTurn

				default:
					fmt.Println("Type h or s")
				}
			}

			if player.Score() <= 21 {
				fmt.Println("\nDealer reveals hand...")
				showState(player, dealer, true)
				dealer.PlayTurn(deck)
				showState(player, dealer, true)
				fmt.Println("\n" + evaluate(player, dealer))
			}
		}

		fmt.Print("\nPlay again? ")
		again, _ := reader.ReadString('\n')
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(again)), "y") {
			fmt.Println("Goodbye.")
			break
		}
	}
}