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

var PortugueseTips = []TipCard{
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

var EnglishTips = []TipCard{
	{
		Title: "1. The Home Row Position",
		Body: `Place your index fingers on the F and J keys (which have tactile bumps).
Your other fingers should rest naturally on the adjacent keys:

Left Hand  : A S D F (Pinky, Ring, Middle, Index)
Right Hand : J K L ; (Index, Middle, Ring, Pinky)

Your thumbs should rest lightly on the Space Bar.`,
	},
	{
		Title: "2. Trust Muscle Memory",
		Body: `The biggest secret to typing fast is to never look at your hands.
Keep your eyes focused on the screen at all times.

If you forget where a key is, try to reach it mentally from
the Home Row instead of looking down. With practice, your fingers will
remember the distances automatically and unconsciously.`,
	},
	{
		Title: "3. Finger Allocation by Columns",
		Body: `Each finger is responsible for a specific diagonal vertical area:

- Left Index: R, T, F, G, V, B, 4, 5
- Right Index: Y, U, H, J, N, M, 6, 7
- Left Middle: E, D, C, 3
- Right Middle: I, K, , (comma), 8
- Left Ring: W, S, X, 2
- Right Ring: O, L, . (period), 9
- Left Pinky: Q, A, Z, 1, Tab, Caps Lock, Shift
- Right Pinky: P, ;, /, [, ], Enter, Backspace`,
	},
	{
		Title: "4. Accuracy is the Path to Speed",
		Body: `Speed is a direct consequence of fluid and correct typing.
If you try to type too fast, you will make mistakes, need to press
Backspace repeatedly, and break your typing rhythm.

Slow down until you can maintain at least 95% accuracy consistently.
Speed will come naturally with error-free repetition.`,
	},
	{
		Title: "5. Posture and Ergonomics",
		Body: `Practicing for hours requires taking care of your body to avoid fatigue:

- Keep your back straight and supported by the chair.
- Your elbows should form an angle of approximately 90 degrees.
- Keep wrists straight, parallel to the keyboard, and suspended (not resting).
- Perform quick hand stretches every 45 minutes of practice.`,
	},
}

func getActiveTips(lang Language) []TipCard {
	if lang == LangPortuguese {
		return PortugueseTips
	}
	return EnglishTips
}

// UpdateTips handles input navigation inside the tips view
func (m *AppModel) UpdateTips(msg tea.KeyMsg) (tea.Cmd, bool) {
	tips := getActiveTips(m.SelectedLanguage)
	switch msg.Type {
	case tea.KeyEsc, tea.KeyLeft, tea.KeyCtrlH:
		if msg.Type == tea.KeyEsc {
			m.State = ViewMenu
			return nil, true
		}
		m.TipsIndex--
		if m.TipsIndex < 0 {
			m.TipsIndex = len(tips) - 1
		}

	case tea.KeyRight, tea.KeySpace, tea.KeyCtrlL:
		m.TipsIndex++
		if m.TipsIndex >= len(tips) {
			m.TipsIndex = 0
		}

	case tea.KeyEnter:
		// Go to next tip on enter, or back to menu if we want
		m.TipsIndex++
		if m.TipsIndex >= len(tips) {
			m.State = ViewMenu
		}
	}
	return nil, true
}

// RenderTipsView draws the tip card UI
func (m *AppModel) RenderTipsView() string {
	styles := m.Theme.GetStyles()
	tips := getActiveTips(m.SelectedLanguage)
	card := tips[m.TipsIndex]

	var headerLabel string
	var progressTpl string
	var navHint string

	if m.SelectedLanguage == LangPortuguese {
		headerLabel = "ugabuga • DICAS DE DIGITACAO"
		progressTpl = "Dica %d de %d"
		navHint = "setas: navegar  •  esc: voltar ao menu"
	} else {
		headerLabel = "ugabuga • TYPING TIPS"
		progressTpl = "Tip %d of %d"
		navHint = "arrows: navigate  •  esc: back to menu"
	}

	headerText := styles.Header.Render(headerLabel)

	progressStr := fmt.Sprintf(progressTpl, m.TipsIndex+1, len(tips))
	progressText := styles.StatsLabel.Render(progressStr)

	// Build tip box
	cardBox := styles.Border.Width(62).Height(14).Align(lipgloss.Left).Render(
		styles.MenuTitle.Render(card.Title) + "\n\n" +
			styles.MenuItem.Render(card.Body),
	)

	navigationHint := styles.Footer.Render(navHint)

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
