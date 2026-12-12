package main

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type itemSearchEntry struct {
	UUID         string `json:"uuid"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	DocumentType string `json:"documentType"`
	SubType      string `json:"subType"`
	Package      string `json:"package"`
	PackageName  string `json:"packageName"`
	ResultType   string `json:"resultType"`
	Icon         string `json:"icon"`
}

type itemSearchResult struct {
	Items    []itemSearchEntry `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int               `json:"total"`
	HasNext  bool              `json:"has_next"`
}

func itemSearchEmbed(query string, result itemSearchResult, filters ...string) *discordgo.MessageEmbed {
	embed := &discordgo.MessageEmbed{
		Title:       "Предметы Foundry",
		Description: "Результаты поиска по запросу **" + escapeDiscordMarkdown(query) + "**.",
		Color:       0x5865F2,
	}
	if len(result.Items) == 0 {
		embed.Description += "\n\nНичего не найдено. Попробуй изменить запрос."
	} else {
		lines := make([]string, 0, len(result.Items))
		for index, item := range result.Items {
			name := truncateLabel(escapeDiscordMarkdown(item.Name))
			itemType := item.SubType
			if itemType == "" {
				itemType = "предмет"
			}
			source := "мир"
			if item.Package != "" || strings.Contains(strings.ToLower(item.ResultType), "compendium") {
				source = "компендиум"
				if item.PackageName != "" {
					source += " · " + truncateLabel(escapeDiscordMarkdown(item.PackageName))
				} else if item.Package != "" {
					source += " · " + truncateLabel(escapeDiscordMarkdown(item.Package))
				}
			}
			uuid := truncateLabel(item.UUID)
			lines = append(lines, fmt.Sprintf("%d. **%s** · %s · %s\n   `%s`", index+1, name, escapeDiscordMarkdown(itemType), source, uuid))
		}
		embed.Description += "\n\n" + strings.Join(lines, "\n")
	}
	if result.Page < 1 {
		result.Page = 1
	}
	footer := fmt.Sprintf("Страница %d · Показано %d из %d", result.Page, len(result.Items), result.Total)
	if result.HasNext {
		next := fmt.Sprintf(" · Следующая: /item-search query:%s page:%d", query, result.Page+1)
		if len(filters) > 0 && filters[0] != "" {
			next += " type:" + filters[0]
		}
		if len(filters) > 1 && filters[1] != "" {
			next += " source:" + filters[1]
		}
		if len(filters) > 2 && filters[2] != "" {
			next += " sort:" + filters[2]
		}
		footer += next
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: footer}
	return embed
}

var foundryHTMLTagPattern = regexp.MustCompile(`<[^>]*>`)

func itemSystemSummary(system map[string]json.RawMessage) (rarity, price, traits, description string) {
	readValue := func(key string) string {
		var field struct {
			Value    any    `json:"value"`
			Currency string `json:"currency"`
		}
		if json.Unmarshal(system[key], &field) != nil || field.Value == nil {
			return ""
		}
		value := fmt.Sprint(field.Value)
		if field.Currency != "" {
			value += " " + field.Currency
		}
		return value
	}
	rarity = readValue("rarity")
	var priceField struct {
		Value json.RawMessage `json:"value"`
	}
	if json.Unmarshal(system["price"], &priceField) == nil {
		var numeric float64
		if json.Unmarshal(priceField.Value, &numeric) == nil {
			price = fmt.Sprint(numeric)
		} else {
			var value struct {
				Value        float64 `json:"value"`
				Denomination string  `json:"denomination"`
				Currency     string  `json:"currency"`
			}
			if json.Unmarshal(priceField.Value, &value) == nil && (value.Value != 0 || value.Denomination != "" || value.Currency != "") {
				unit := value.Denomination
				if unit == "" {
					unit = value.Currency
				}
				price = fmt.Sprint(value.Value)
				if unit != "" {
					price += " " + unit
				}
			} else {
				var coins map[string]json.RawMessage
				if json.Unmarshal(priceField.Value, &coins) == nil {
					parts := make([]string, 0, 4)
					for _, denomination := range []string{"pp", "gp", "sp", "cp"} {
						raw := coins[denomination]
						if len(raw) == 0 {
							continue
						}
						var amount json.Number
						decoder := json.NewDecoder(strings.NewReader(string(raw)))
						decoder.UseNumber()
						if decoder.Decode(&amount) == nil && amount.String() != "0" {
							parts = append(parts, amount.String()+" "+denomination)
						}
					}
					price = strings.Join(parts, ", ")
				}
			}
		}
	}
	var traitField struct {
		Value []string `json:"value"`
	}
	if json.Unmarshal(system["traits"], &traitField) == nil {
		traits = strings.Join(traitField.Value, ", ")
	}
	var descriptionField struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(system["description"], &descriptionField) == nil {
		description = foundryHTMLTagPattern.ReplaceAllString(descriptionField.Value, " ")
		description = strings.Join(strings.Fields(html.UnescapeString(description)), " ")
		if len([]rune(description)) > 900 {
			description = string([]rune(description)[:897]) + "..."
		}
	}
	return rarity, price, traits, description
}
