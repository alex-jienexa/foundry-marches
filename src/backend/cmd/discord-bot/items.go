package main

import (
	"fmt"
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

func itemSearchEmbed(query string, result itemSearchResult) *discordgo.MessageEmbed {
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
		footer += fmt.Sprintf(" · Следующая: /item-search query:%s page:%d", query, result.Page+1)
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: footer}
	return embed
}
