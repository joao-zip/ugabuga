package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TipCard struct {
	Title string
	Body  string
}

var TypingTips = []TipCard{
	{
		Title: "1. A Posicao Inicial (Home Row)",
		Body: `Posicione seus dedos indicadores sobre as teclas F e J (que possuem marcas tateis).
Seus outros dedos devem descansar naturalmente nas teclas adjacentes:

Mao Esquerda : A S D F (Minimo, Anelar, Medio, Indicador)
Mao Direita   : J K L ; (Indicador, Medio, Anelar, Minimo)

Os dedoes devem ficar posicionados levemente sobre a Barra de Espaco.`,
	},
	{
		Title: "2. Confie na Memoria Muscular",
		Body: `O maior segredo para digitar rapido e nunca olhar para as maos.
Mantenha seus olhos focados na tela o tempo todo.

Se esquecer onde fica uma tecla, tente alcanca-la mentalmente a partir
da Home Row em vez de olhar para baixo. Com a pratica, seus dedos vao se
lembrar das distancias sozinhos de forma inconsciente.`,
	},
	{
		Title: "3. Divisao de Dedos por Colunas",
		Body: `Cada dedo e responsavel por uma area vertical diagonal especifica:

- Indicador Esquerdo: R, T, F, G, V, B, 4, 5
- Indicador Direito: Y, U, H, J, N, M, 6, 7
- Medio Esquerdo: E, D, C, 3
- Medio Direito: I, K, , (virgula), 8
- Anelar Esquerdo: W, S, X, 2
- Anelar Direito: O, L, . (ponto), 9
- Minimo Esquerdo: Q, A, Z, 1, Tab, Caps Lock, Shift
- Minimo Direito: P, ;, /, [, ], Enter, Backspace`,
	},
	{
		Title: "4. Precisao e o Caminho para a Velocidade",
		Body: `Velocidade e uma consequencia direta de uma digitacao fluida e correta.
Se voce tentar digitar rapido demais, cometera erros, precisara pressionar
Backspace repetidamente e quebrara todo o ritmo de digitacao.

Diminua o passo ate manter pelo menos 95% de precisao de forma constante.
A velocidade vira sozinha com a repeticao livre de erros.`,
	},
	{
		Title: "5. Postura e Ergonomia",
		Body: `Praticar por horas exige cuidar do seu corpo para evitar fadiga e lesoes:

- Mantenha as costas eretas e apoiadas na cadeira.
- Seus cotovelos devem formar um angulo de aproximadamente 90 graus.
- Mantenha os pulsos retos, paralelos ao teclado e suspensos (nao encostados).
- Facam alongamentos rapidos nas maos a cada 45 minutos de treino.`,
	},
}

// UpdateTips handles input navigation inside the tips view
func (m *AppModel) UpdateTips(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyLeft, tea.KeyCtrlH:
		if msg.Type == tea.KeyEsc {
			m.State = ViewMenu
			return nil, true
		}
		m.TipsIndex--
		if m.TipsIndex < 0 {
			m.TipsIndex = len(TypingTips) - 1
		}

	case tea.KeyRight, tea.KeySpace, tea.KeyCtrlL:
		m.TipsIndex++
		if m.TipsIndex >= len(TypingTips) {
			m.TipsIndex = 0
		}

	case tea.KeyEnter:
		// Go to next tip on enter, or back to menu if we want
		m.TipsIndex++
		if m.TipsIndex >= len(TypingTips) {
			m.State = ViewMenu
		}
	}
	return nil, true
}

// RenderTipsView draws the tip card UI
func (m *AppModel) RenderTipsView() string {
	styles := m.Theme.GetStyles()
	card := TypingTips[m.TipsIndex]

	headerText := styles.Header.Render("ugabuga • DICAS DE DIGITACAO")

	progressStr := fmt.Sprintf("Dica %d de %d", m.TipsIndex+1, len(TypingTips))
	progressText := styles.StatsLabel.Render(progressStr)

	// Build tip box
	cardBox := styles.Border.Width(62).Height(14).Align(lipgloss.Left).Render(
		styles.MenuTitle.Render(card.Title) + "\n\n" +
			styles.MenuItem.Render(card.Body),
	)

	navigationHint := styles.Footer.Render("setas: navegar  •  esc: voltar ao menu")

	return lipgloss.JoinVertical(
		lipgloss.Center,
		headerText,
		progressText,
		"",
		cardBox,
		"",
		navigationHint,
	)
}
