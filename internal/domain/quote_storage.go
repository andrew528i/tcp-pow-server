package domain

type QuoteStorage interface {
	Random() *Quote
}
