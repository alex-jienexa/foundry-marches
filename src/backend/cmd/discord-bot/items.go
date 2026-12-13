package main

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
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

func truncateButtonLabel(value string) string {
	const maxRunes = 80
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes-1]) + "…"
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
		page := result.Page
		if page < 1 {
			page = 1
		}
		pageSize := result.PageSize
		if pageSize < 1 {
			pageSize = 10
		}
		firstNumber := (page-1)*pageSize + 1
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
			lines = append(lines, fmt.Sprintf("%d. **%s** · %s · %s\n   `%s`", firstNumber+index, name, escapeDiscordMarkdown(itemType), source, uuid))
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

type itemReferenceResolver func(string) (string, error)

func readFoundryMacro(source string, start int) (kind, body, label string, end int, ok bool) {
	open := strings.IndexByte(source[start:], '[')
	if open < 2 {
		return "", "", "", start, false
	}
	open += start
	kind = source[start+1 : open]
	for _, r := range kind {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return "", "", "", start, false
		}
	}
	depth, close := 1, open+1
	for ; close < len(source) && depth > 0; close++ {
		switch source[close] {
		case '[':
			depth++
		case ']':
			depth--
		}
	}
	if depth != 0 {
		return "", "", "", start, false
	}
	body, end = source[open+1:close-1], close
	if end < len(source) && source[end] == '{' {
		depth, labelEnd := 1, end+1
		for ; labelEnd < len(source) && depth > 0; labelEnd++ {
			switch source[labelEnd] {
			case '{':
				depth++
			case '}':
				depth--
			}
		}
		if depth == 0 {
			label = source[end+1 : labelEnd-1]
			end = labelEnd
		}
	}
	return kind, body, label, end, true
}

func renderFoundryDescription(source string, resolve itemReferenceResolver) (string, []string) {
	var out strings.Builder
	var refs []string
	seen := make(map[string]bool)
	for i := 0; i < len(source); {
		if source[i] == '@' {
			kind, body, label, end, ok := readFoundryMacro(source, i)
			if ok {
				value, uuid := renderFoundryMacroValue(kind, body, label, resolve)
				out.WriteString(value)
				if uuid != "" && !seen[uuid] {
					seen[uuid] = true
					refs = append(refs, uuid)
				}
				i = end
				continue
			}
		}
		out.WriteByte(source[i])
		i++
	}
	value := out.String()
	value = regexp.MustCompile("(?i)<br\\s*/?>").ReplaceAllString(value, "\n")
	value = regexp.MustCompile("(?i)<(?:strong|b)(?:\\s+[^>]*)?>").ReplaceAllString(value, "**")
	value = regexp.MustCompile("(?i)</(?:strong|b)>").ReplaceAllString(value, "**")
	value = regexp.MustCompile("(?i)<(?:em|i)(?:\\s+[^>]*)?>").ReplaceAllString(value, "*")
	value = regexp.MustCompile("(?i)</(?:em|i)>").ReplaceAllString(value, "*")
	value = regexp.MustCompile("(?i)<li(?:\\s+[^>]*)?>").ReplaceAllString(value, "\n• ")
	value = regexp.MustCompile("(?i)</?(?:p|div|h[1-6]|ul|ol|li|blockquote|section|article)(?:\\s+[^>]*)?>").ReplaceAllString(value, "\n")
	value = foundryHTMLTagPattern.ReplaceAllString(value, "")
	value = html.UnescapeString(value)
	value = strings.TrimSpace(value)
	if len([]rune(value)) > 3500 {
		value = string([]rune(value)[:3497]) + "..."
	}
	return value, refs
}

func renderFoundryMacroValue(kind, body, label string, resolve itemReferenceResolver) (string, string) {
	body, label = strings.TrimSpace(body), strings.TrimSpace(label)
	switch strings.ToLower(kind) {
	case "uuid":
		if resolve != nil {
			if name, err := resolve(body); err == nil && strings.TrimSpace(name) != "" {
				label = name
			}
		}
		if label == "" {
			label = body
		}
		return "__" + escapeDiscordMarkdown(label) + "__", body
	case "glyph":
		action := strings.TrimSpace(strings.TrimPrefix(body, "Action"))
		switch strings.ToLower(action) {
		case "1":
			return "◆ 1 действие", ""
		case "2":
			return "◆◆ 2 действия", ""
		case "3":
			return "◆◆◆ 3 действия", ""
		case "free":
			return "◇ свободное действие", ""
		case "reaction":
			return "↶ реакция", ""
		default:
			return "◆ " + escapeDiscordMarkdown(action), ""
		}
	case "trait":
		if label == "" {
			label = body
		}
		return "*" + escapeDiscordMarkdown(label) + "*", ""
	case "damage", "healing":
		if label == "" {
			label = body
		}
		formula := strings.ReplaceAll(escapeDiscordMarkdown(label), "\\+", "+")
		return "**" + formula + "**", ""
	default:
		if label != "" {
			return escapeDiscordMarkdown(label), ""
		}
		return escapeDiscordMarkdown(body), ""
	}
}

func itemDetailReferenceButtons(uuids []string, names map[string]string) []discordgo.MessageComponent {
	var rows []discordgo.MessageComponent
	for start := 0; start < len(uuids) && start < 25; start += 5 {
		end := start + 5
		if end > len(uuids) {
			end = len(uuids)
		}
		buttons := make([]discordgo.MessageComponent, 0, end-start)
		for _, uuid := range uuids[start:end] {
			if len(uuid) > 85 {
				continue
			}
			name := names[uuid]
			if name == "" {
				name = uuid
			}
			buttons = append(buttons, discordgo.Button{Label: truncateLabel("Открыть: " + name), Style: discordgo.SecondaryButton, CustomID: "fm-item-info:" + uuid})
		}
		if len(buttons) > 0 {
			rows = append(rows, discordgo.ActionsRow{Components: buttons})
		}
	}
	return rows
}

func itemRawString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return strings.TrimSpace(value)
	}
	var number json.Number
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if decoder.Decode(&number) == nil {
		return number.String()
	}
	return ""
}
func itemRawInt(raw json.RawMessage) (int, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var value int
	if json.Unmarshal(raw, &value) == nil {
		return value, true
	}
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		return int(number), true
	}
	return 0, false
}
func itemSystemInt(system map[string]json.RawMessage, key string) (int, bool) {
	raw := system[key]
	if value := itemObjectField(raw, "value"); len(value) > 0 {
		if parsed, ok := itemRawInt(value); ok {
			return parsed, true
		}
	}
	return itemRawInt(raw)
}
func itemObjectField(raw json.RawMessage, key string) json.RawMessage {
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil {
		return nil
	}
	return object[key]
}
func uniqueNonEmptyStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
func itemRuneSummary(system map[string]json.RawMessage, armor bool) string {
	potency, hasPotency := itemRawInt(itemObjectField(system["runes"], "potency"))
	parts := make([]string, 0, 3)
	if hasPotency && potency > 0 {
		parts = append(parts, fmt.Sprintf("руна мощи +%d", potency))
	}
	if armor {
		if resilient, ok := itemRawInt(itemObjectField(system["runes"], "resilient")); ok && resilient > 0 {
			name := "стойкости"
			if resilient == 2 {
				name = "большой стойкости"
			} else if resilient >= 3 {
				name = "совершенной стойкости"
			}
			parts = append(parts, "руна "+name)
		}
	} else if striking, ok := itemRawInt(itemObjectField(system["runes"], "striking")); ok && striking > 0 {
		name := "разящего"
		if striking == 2 {
			name = "большого разящего"
		} else if striking >= 3 {
			name = "совершенного разящего"
		}
		parts = append(parts, "руна "+name)
	}
	var properties []string
	if json.Unmarshal(itemObjectField(system["runes"], "property"), &properties) == nil {
		if properties = uniqueNonEmptyStrings(properties); len(properties) > 0 {
			parts = append(parts, "свойства: "+strings.Join(properties, ", "))
		}
	}
	return strings.Join(parts, "; ")
}
func itemWeaponFields(system map[string]json.RawMessage) []*discordgo.MessageEmbedField {
	var fields []*discordgo.MessageEmbedField
	usage := itemRawString(itemObjectField(system["usage"], "value"))
	hands := map[string]string{"held-in-one-hand": "1 рука", "held-in-two-hands": "2 руки", "held-in-one-or-two-hands": "1 или 2 руки", "held-in-one-plus-one-hands": "1 или 2 руки"}
	if value := hands[usage]; value != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Удержание", Value: value, Inline: true})
	}
	damage := system["damage"]
	dice, hasDice := itemRawInt(itemObjectField(damage, "dice"))
	die := itemRawString(itemObjectField(damage, "die"))
	damageType := itemRawString(itemObjectField(damage, "damageType"))
	damageTypes := map[string]string{"bludgeoning": "дробящий", "piercing": "колющий", "slashing": "рубящий", "fire": "огонь", "cold": "холод", "electricity": "электричество", "acid": "кислота", "sonic": "звук", "poison": "яд", "mental": "ментальный"}
	if hasDice && dice > 0 && die != "" {
		value := fmt.Sprintf("%dd%s", dice, strings.TrimPrefix(strings.ToLower(die), "d"))
		if translated := damageTypes[damageType]; translated != "" {
			value += " " + translated
		} else if damageType != "" {
			value += " (" + damageType + ")"
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Урон", Value: escapeDiscordMarkdown(value), Inline: true})
	}
	rangeRaw := system["range"]
	rangeValue := itemRawString(rangeRaw)
	if rangeValue == "" {
		rangeValue = itemRawString(itemObjectField(rangeRaw, "increment"))
	}
	if rangeValue == "" {
		rangeValue = itemRawString(itemObjectField(rangeRaw, "value"))
	}
	if rangeValue != "" && rangeValue != "0" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Шаг дистанции", Value: escapeDiscordMarkdown(rangeValue + " фт."), Inline: true})
	}
	if runes := itemRuneSummary(system, false); runes != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Дополнительные руны", Value: truncateLabel(escapeDiscordMarkdown(runes)), Inline: false})
	}
	return fields
}
func itemArmorFields(system map[string]json.RawMessage) []*discordgo.MessageEmbedField {
	var fields []*discordgo.MessageEmbedField
	categories := map[string]string{"light": "лёгкая", "medium": "средняя", "heavy": "тяжёлая", "unarmored": "без доспеха"}
	if category := itemRawString(system["category"]); category != "" {
		value := categories[category]
		if value == "" {
			value = category
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Тип брони", Value: escapeDiscordMarkdown(value), Inline: true})
	}
	if value, ok := itemSystemInt(system, "acBonus"); ok {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Бонус к КД", Value: fmt.Sprintf("+%d", value), Inline: true})
	}
	if value, ok := itemSystemInt(system, "dexCap"); ok {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Максимальный бонус Ловкости", Value: fmt.Sprintf("+%d", value), Inline: true})
	}
	if value, ok := itemSystemInt(system, "strength"); ok && value > 0 {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Требуемая Сила", Value: fmt.Sprintf("%d", value), Inline: true})
	}
	if value, ok := itemSystemInt(system, "checkPenalty"); ok && value != 0 {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Штраф к навыкам", Value: fmt.Sprintf("%d", value), Inline: true})
	}
	if runes := itemRuneSummary(system, true); runes != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Дополнительные руны", Value: truncateLabel(escapeDiscordMarkdown(runes)), Inline: false})
	}
	return fields
}
func itemSpellFields(system map[string]json.RawMessage) []*discordgo.MessageEmbedField {
	var fields []*discordgo.MessageEmbedField
	actions := itemRawString(itemObjectField(system["time"], "value"))
	if actions == "" {
		actions = itemRawString(itemObjectField(system["actions"], "value"))
	}
	if actions != "" {
		labels := map[string]string{"1": "◆ 1 действие", "2": "◆◆ 2 действия", "3": "◆◆◆ 3 действия", "free": "◇ свободное действие", "reaction": "↶ реакция"}
		if label := labels[strings.ToLower(actions)]; label != "" {
			actions = label
		} else if _, err := strconv.Atoi(actions); err == nil {
			actions += " действия"
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Сотворение", Value: escapeDiscordMarkdown(actions), Inline: true})
	}
	traditionLabels := map[string]string{"arcane": "арканная", "divine": "сакральная", "occult": "оккультная", "primal": "природная"}
	var traitData struct {
		Traditions []string `json:"traditions"`
	}
	if json.Unmarshal(system["traits"], &traitData) == nil {
		var traditions []string
		for _, tradition := range uniqueNonEmptyStrings(traitData.Traditions) {
			if label := traditionLabels[strings.ToLower(tradition)]; label != "" {
				traditions = append(traditions, label)
			}
		}
		if len(traditions) > 0 {
			label := "Традиции"
			if len(traditions) == 1 {
				label = "Традиция"
			}
			fields = append(fields, &discordgo.MessageEmbedField{Name: label, Value: strings.Join(traditions, ", "), Inline: true})
		}
	}
	var damageEntries map[string]json.RawMessage
	if json.Unmarshal(system["damage"], &damageEntries) == nil {
		keys := make([]string, 0, len(damageEntries))
		for key := range damageEntries {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		damageTypes := map[string]string{"bludgeoning": "дробящий", "piercing": "колющий", "slashing": "рубящий", "fire": "огнём", "cold": "холодом", "electricity": "электричеством", "acid": "кислотой", "sonic": "звуком", "poison": "ядом", "mental": "ментальный", "force": "силой", "spirit": "духовный", "vitality": "жизненный", "void": "негативной энергией"}
		var parts []string
		for _, key := range keys {
			entry := damageEntries[key]
			formula := itemRawString(itemObjectField(entry, "formula"))
			if formula == "" {
				continue
			}
			kind := strings.ToLower(itemRawString(itemObjectField(entry, "type")))
			if label := damageTypes[kind]; label != "" {
				formula += " " + label
			} else if kind != "" {
				formula += " (" + kind + ")"
			}
			parts = append(parts, formula)
		}
		if len(parts) > 0 {
			fields = append(fields, &discordgo.MessageEmbedField{Name: "Урон", Value: truncateLabel(escapeDiscordMarkdown(strings.Join(parts, "; "))), Inline: true})
		}
	}
	if value := itemRawString(itemObjectField(system["range"], "value")); value != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Дистанция", Value: truncateLabel(escapeDiscordMarkdown(value)), Inline: true})
	}
	if area := system["area"]; len(area) > 0 && string(area) != "null" {
		kind := itemRawString(itemObjectField(area, "type"))
		size := itemRawString(itemObjectField(area, "value"))
		areaTypes := map[string]string{"burst": "взрыв", "cone": "конус", "emanation": "эманация", "line": "линия"}
		if label := areaTypes[kind]; label != "" {
			kind = label
		}
		if size != "" && kind != "" {
			fields = append(fields, &discordgo.MessageEmbedField{Name: "Область", Value: escapeDiscordMarkdown(size + "-футовый " + kind), Inline: true})
		}
	}
	if target := itemRawString(itemObjectField(system["target"], "value")); target != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Цель", Value: truncateLabel(escapeDiscordMarkdown(target)), Inline: true})
	}
	if duration := itemRawString(itemObjectField(system["duration"], "value")); duration != "" {
		if string(itemObjectField(system["duration"], "sustained")) == "true" {
			duration += " (поддерживаемое)"
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Длительность", Value: truncateLabel(escapeDiscordMarkdown(duration)), Inline: true})
	}
	save := itemObjectField(system["defense"], "save")
	if len(save) == 0 {
		save = itemObjectField(system["defense"], "savingThrow")
	}
	statistic := itemRawString(itemObjectField(save, "statistic"))
	basic := string(itemObjectField(save, "basic")) == "true"
	saves := map[string]string{"fortitude": "Стойкость", "reflex": "Рефлекс", "will": "Воля"}
	if label := saves[strings.ToLower(statistic)]; label != "" {
		value := label + " (спасбросок)"
		if basic {
			value = label + " (базовый спасбросок)"
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Защита", Value: value, Inline: true})
	}
	return fields
}
func itemSpecificMetadataFields(itemType string, system map[string]json.RawMessage) []*discordgo.MessageEmbedField {
	switch strings.ToLower(itemType) {
	case "weapon":
		return itemWeaponFields(system)
	case "armor":
		return itemArmorFields(system)
	case "spell":
		return itemSpellFields(system)
	default:
		return nil
	}
}

func itemSystemMetadataFields(system map[string]json.RawMessage) []*discordgo.MessageEmbedField {
	labels := []struct {
		key, label string
	}{
		{"actions", "Действия"}, {"actionType", "Тип действия"}, {"traditions", "Традиции"}, {"tradition", "Традиция"},
		{"frequency", "Частота"}, {"requirements", "Требования"}, {"trigger", "Триггер"}, {"cost", "Стоимость применения"},
		{"materials", "Материалы"},
		{"prerequisites", "Предварительные условия"}, {"access", "Доступ"}, {"spellType", "Тип заклинания"},
	}
	var fields []*discordgo.MessageEmbedField
	for _, entry := range labels {
		raw := system[entry.key]
		if len(raw) == 0 {
			continue
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) == nil && len(obj["value"]) > 0 {
			raw = obj["value"]
		}
		var value string
		if json.Unmarshal(raw, &value) == nil {
			value = strings.TrimSpace(value)
		} else {
			var values []string
			if json.Unmarshal(raw, &values) == nil {
				value = strings.Join(values, ", ")
			} else {
				var generic any
				if json.Unmarshal(raw, &generic) == nil {
					value = fmt.Sprint(generic)
				}
			}
		}
		value = strings.TrimSpace(value)
		if value == "" || value == "null" || value == "[]" || value == "{}" {
			continue
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: entry.label, Value: truncateLabel(escapeDiscordMarkdown(value)), Inline: true})
	}
	return fields
}

func itemReferencePayload(id identity, uuid string) map[string]any {
	encoded, _ := json.Marshal(id)
	var payload map[string]any
	_ = json.Unmarshal(encoded, &payload)
	payload["uuid"] = uuid
	return payload
}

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
		description = strings.TrimSpace(descriptionField.Value)
		if len([]rune(description)) > 3500 {
			description = string([]rune(description)[:3497]) + "..."
		}
	}
	return rarity, price, traits, description
}
