package main

func main() {
	filename := "my-deck"
	cards := newDeck()
	hand, remainingDeck := deal(cards, 4)
	hand.print()
	remainingDeck.print()
	cards.saveToFile(filename)

	cardsFromDeck := newDeckFromFile(filename)
	cardsFromDeck.print()
	cardsFromDeck.shuffle()
	cardsFromDeck.print()
}
