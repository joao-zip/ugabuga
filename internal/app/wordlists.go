package app

import (
	"math/rand"
	"strings"
	"time"
)

var EnglishWords = []string{
	"the", "be", "to", "of", "and", "a", "in", "that", "have", "i", "it", "for", "not", "on", "with", "he", "as", "you", "do", "at",
	"this", "but", "his", "by", "from", "they", "we", "say", "her", "she", "or", "an", "will", "my", "one", "all", "would", "there",
	"their", "what", "so", "up", "out", "if", "about", "who", "get", "which", "go", "me", "when", "make", "can", "like", "time", "no",
	"just", "him", "know", "take", "people", "into", "year", "your", "good", "some", "could", "them", "see", "other", "than", "then",
	"now", "look", "only", "come", "its", "over", "think", "also", "back", "after", "use", "two", "how", "our", "work", "first",
	"well", "way", "even", "new", "want", "because", "any", "these", "give", "day", "most", "us", "are", "was", "were", "been", "has",
	"had", "said", "were", "did", "many", "most", "more", "make", "made", "way", "find", "long", "down", "day", "did", "get", "come",
	"may", "part", "such", "over", "own", "man", "even", "most", "same", "here", "each", "other", "our", "some", "good", "sentence",
	"great", "think", "say", "help", "low", "line", "before", "turn", "cause", "much", "mean", "before", "move", "right", "boy",
	"old", "too", "same", "she", "all", "there", "when", "up", "use", "your", "how", "said", "an", "each", "she", "which", "do",
}

var PortugueseWords = []string{
	"o", "a", "de", "que", "do", "da", "em", "um", "para", "com", "nao", "uma", "os", "no", "na", "se", "por", "mais", "as", "como",
	"mas", "ao", "ele", "ela", "sua", "seu", "ou", "quando", "muito", "nos", "ja", "eu", "tambem", "so", "pelo", "pela", "ate", "isso",
	"entre", "depois", "sem", "mesmo", "aos", "ter", "seus", "suas", "sobre", "onde", "casa", "tempo", "ano", "dia", "vida", "trabalho",
	"governo", "pais", "pessoas", "grupo", "fazer", "dizer", "ir", "ver", "dar", "saber", "querer", "ficar", "passar", "outro", "outra",
	"este", "esta", "todos", "todas", "grande", "primeiro", "bem", "assim", "portanto", "entao", "nada", "coisa", "novo", "nova",
	"caso", "exemplo", "parte", "algum", "alguma", "estado", "presidente", "cidade", "escola", "familia", "mundo", "tempo", "fazer",
	"ver", "ir", "com", "esta", "pode", "ser", "ter", "haver", "falar", "poder", "amar", "cantar", "partir", "escrever", "ler", "ouvir",
	"velho", "jovem", "novo", "bom", "mau", "belo", "feio", "rapido", "lento", "facil", "dificil", "importante", "principal", "verdade",
	"hoje", "ontem", "amanha", "sempre", "nunca", "talvez", "bastante", "pouco", "quase", "dentro", "fora", "cima", "baixo", "atras",
}

func GenerateText(lang Language, count int) string {
	var pool []string
	if lang == LangPortuguese {
		pool = PortugueseWords
	} else {
		pool = EnglishWords
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	words := make([]string, count)
	for i := 0; i < count; i++ {
		words[i] = pool[r.Intn(len(pool))]
	}
	return strings.Join(words, " ")
}
