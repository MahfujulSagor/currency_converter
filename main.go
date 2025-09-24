package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	step     int
	fromList list.Model
	toList   list.Model
	amount   textinput.Model
	from     string
	to       string
	result   string
	err      string
}

// Frankfurter API response
type ApiResponse struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

var currencies = []string{"USD", "AUD", "CAD", "BRL", "EUR", "GBP", "JPY"}

func initialModel() *model {
	items := make([]list.Item, len(currencies))
	for i, c := range currencies {
		items[i] = listItem(c)
	}

	fromList := list.New(items, list.NewDefaultDelegate(), 20, 8)
	fromList.Title = "Select FROM currency"

	toList := list.New(items, list.NewDefaultDelegate(), 20, 8)
	toList.Title = "Select TO currency"

	ti := textinput.New()
	ti.Placeholder = "Enter amount:"
	ti.Focus()

	return &model{
		step:     0,
		fromList: fromList,
		toList:   toList,
		amount:   ti,
	}
}

// implement list.item
type listItem string

func (i listItem) Title() string       { return string(i) }
func (i listItem) Description() string { return "" }
func (i listItem) FilterValue() string { return string(i) }

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if m.step == 0 {
				m.from = string(m.fromList.SelectedItem().(listItem))
				m.step = 1
				return m, nil
			} else if m.step == 1 {
				m.to = string(m.toList.SelectedItem().(listItem))
				m.step = 2
				return m, nil
			} else if m.step == 2 {
				val, err := strconv.ParseFloat(m.amount.Value(), 64)
				if err != nil {
					m.err = "Invalid number"
				} else {
					// Call free API
					url := fmt.Sprintf("https://api.frankfurter.dev/v1/latest?base=%s&symbols=%s", m.from, m.to)
					resp, err := http.Get(url)
					if err != nil {
						m.err = err.Error()
						return m, nil
					}
					defer resp.Body.Close()

					var apiResp ApiResponse
					if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
						m.err = err.Error()
						return m, nil
					}

					converted := val * apiResp.Rates[m.to]
					m.result = fmt.Sprintf("%.2f %s = %.2f %s", val, m.from, converted, m.to)
				}
				return m, nil
			}
		}
	}

	if m.step == 0 {
		var cmd tea.Cmd
		m.fromList, cmd = m.fromList.Update(msg)
		return m, cmd
	}
	if m.step == 1 {
		var cmd tea.Cmd
		m.toList, cmd = m.toList.Update(msg)
		return m, cmd
	}
	if m.step == 2 {
		var cmd tea.Cmd
		m.amount, cmd = m.amount.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) View() string {
	switch m.step {
	case 0:
		return m.fromList.View()
	case 1:
		return m.toList.View()
	case 2:
		return "Enter amount:\n" + m.amount.View() + "\n\n" + m.result + "\n" + m.err
	}
	return "Done"
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
