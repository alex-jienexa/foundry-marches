package discordapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type itemDealRequest struct {
	identityRequest
	Action              string `json:"action"`
	DealID              string `json:"deal_id"`
	Mode                string `json:"mode"`
	AdventureID         string `json:"adventure_id"`
	SourceCharacterID   string `json:"source_character_id"`
	TargetCharacterID   string `json:"target_character_id"`
	SourceCharacterName string `json:"source_character_name,omitempty"`
	TargetCharacterName string `json:"target_character_name,omitempty"`
	ItemUUID            string `json:"item_uuid"`
	ItemName            string `json:"item_name"`
	Quantity            int    `json:"quantity"`
	LineID              string `json:"line_id"`
	Revision            int    `json:"revision"`
}

type itemDealLine struct {
	ID                  string `json:"id"`
	SourceSide          string `json:"source_side"`
	SourceCharacterID   string `json:"source_character_id,omitempty"`
	TargetCharacterID   string `json:"target_character_id"`
	SourceCharacterName string `json:"source_character_name,omitempty"`
	TargetCharacterName string `json:"target_character_name,omitempty"`
	ItemUUID            string `json:"item_uuid"`
	ItemName            string `json:"item_name"`
	Quantity            int    `json:"quantity"`
	SourceKind          string `json:"source_kind"`
}

func (h *Handler) itemDeals(w http.ResponseWriter, r *http.Request) {
	var req itemDealRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, canManage, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	switch strings.TrimSpace(req.Action) {
	case "create":
		h.createItemDeal(w, r, req, userID, canManage)
	case "list":
		h.listItemDeals(w, r, userID)
	case "targets":
		h.listItemDealTargets(w, r, userID)
	case "get":
		h.getItemDeal(w, r, req, userID)
	case "add":
		h.changeItemDealLine(w, r, req, userID, canManage, "add")
	case "quantity":
		h.changeItemDealLine(w, r, req, userID, canManage, "quantity")
	case "remove":
		h.changeItemDealLine(w, r, req, userID, canManage, "remove")
	case "approve":
		h.approveItemDeal(w, r, req, userID, canManage)
	case "reject":
		h.transitionItemDeal(w, r, req, userID, canManage, "rejected")
	case "cancel":
		h.transitionItemDeal(w, r, req, userID, canManage, "cancelled")
	default:
		writeError(w, http.StatusBadRequest, "неизвестное действие сделки")
	}
}

func (h *Handler) listItemDealTargets(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.db.QueryContext(r.Context(), `
SELECT c.id::text, c.name, COALESCE(u.display_name, 'Игрок'),
       c.status
FROM characters c
JOIN users u ON u.id = c.owner_user_id
WHERE c.status = 'active'
  AND c.owner_user_id <> $1
  AND EXISTS (
    SELECT 1 FROM foundry_actors fa
    WHERE fa.character_id = c.id AND fa.world_id = $2
      AND fa.owner_confirmed_at IS NOT NULL
      AND fa.owner_confirmed_at > COALESCE(
        (SELECT MAX(ct.created_at) FROM character_transfers ct WHERE ct.character_id = c.id),
        fa.linked_at
      )
      AND fa.snapshot->>'type' = 'character'
  )
ORDER BY c.name
LIMIT 100
`, userID, h.worldID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить персонажей для сделки")
		return
	}
	defer rows.Close()
	type target struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		OwnerName string `json:"owner_name"`
		Status    string `json:"status"`
	}
	targets := make([]target, 0)
	for rows.Next() {
		var item target
		if err := rows.Scan(&item.ID, &item.Name, &item.OwnerName, &item.Status); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать список персонажей")
			return
		}
		targets = append(targets, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать список персонажей")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"characters": targets})
}

func (h *Handler) createItemDeal(w http.ResponseWriter, r *http.Request, req itemDealRequest, userID string, canManage bool) {
	req.Mode = strings.TrimSpace(req.Mode)
	req.ItemUUID = strings.TrimSpace(req.ItemUUID)
	req.ItemName = strings.TrimSpace(req.ItemName)
	if req.Quantity < 1 || req.Quantity > 999 || req.ItemUUID == "" || req.ItemName == "" || len(req.ItemUUID) > 512 || len(req.ItemName) > 256 {
		writeError(w, http.StatusBadRequest, "укажи предмет и количество от 1 до 999")
		return
	}
	if req.Mode != "exchange" && req.Mode != "gm" {
		writeError(w, http.StatusBadRequest, "режим сделки должен быть exchange или gm")
		return
	}
	if req.Mode == "gm" && !canManage {
		writeError(w, http.StatusForbidden, "сделку с Мастером может создать только пользователь с foundry.manage")
		return
	}
	if req.Mode == "exchange" && (!operationUUIDPattern.MatchString(req.SourceCharacterID) || !operationUUIDPattern.MatchString(req.TargetCharacterID) || req.SourceCharacterID == req.TargetCharacterID) {
		writeError(w, http.StatusBadRequest, "для обмена нужны два разных персонажа")
		return
	}
	if req.Mode == "gm" && (!operationUUIDPattern.MatchString(req.TargetCharacterID) || !strings.HasPrefix(req.ItemUUID, "Compendium.") && !strings.HasPrefix(req.ItemUUID, "Item.")) {
		writeError(w, http.StatusBadRequest, "сделка с Мастером пока поддерживает выдачу Compendium/World Item существующему персонажу")
		return
	}
	if req.Mode == "exchange" && !strings.HasPrefix(req.ItemUUID, "Actor.") {
		writeError(w, http.StatusBadRequest, "в обмене между персонажами можно предлагать только предметы из Actor")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать сделку")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var sourceOwner, targetOwner string
	if req.Mode == "exchange" {
		err = tx.QueryRowContext(r.Context(), `SELECT owner_user_id::text FROM characters WHERE id=$1 AND status='active' FOR SHARE`, req.SourceCharacterID).Scan(&sourceOwner)
		if err != nil {
			writeError(w, http.StatusNotFound, "персонаж-источник недоступен")
			return
		}
		if sourceOwner != userID {
			writeError(w, http.StatusForbidden, "предлагать предметы можно только из собственного персонажа")
			return
		}
	}
	err = tx.QueryRowContext(r.Context(), `SELECT owner_user_id::text FROM characters WHERE id=$1 AND status='active' FOR SHARE`, req.TargetCharacterID).Scan(&targetOwner)
	if err != nil {
		writeError(w, http.StatusNotFound, "персонаж-получатель недоступен")
		return
	}
	if req.Mode == "exchange" && targetOwner == userID {
		writeError(w, http.StatusBadRequest, "нельзя обмениваться с собственным персонажем")
		return
	}
	if req.Mode == "gm" && targetOwner == userID {
		writeError(w, http.StatusBadRequest, "нельзя создать сделку с Мастером для собственного персонажа")
		return
	}
	var adventure any
	if req.AdventureID != "" {
		var gm string
		err = tx.QueryRowContext(r.Context(), `SELECT gm_user_id::text FROM adventures WHERE id=$1 AND world_id=$2`, req.AdventureID, h.worldID).Scan(&gm)
		if err != nil {
			writeError(w, http.StatusNotFound, "приключение не найдено")
			return
		}
		if req.Mode == "gm" && gm != userID {
			writeError(w, http.StatusForbidden, "создавать сделку может только Мастер приключения")
			return
		}
		adventure = req.AdventureID
	} else if req.Mode == "gm" {
		writeError(w, http.StatusBadRequest, "для сделки с Мастером укажи приключение")
		return
	}
	var dealPlayer, counterparty any
	var playerCharacter, counterpartyCharacter any
	if req.Mode == "exchange" {
		dealPlayer = userID
		counterparty = targetOwner
		playerCharacter = req.SourceCharacterID
		counterpartyCharacter = req.TargetCharacterID
	} else {
		dealPlayer = targetOwner
		playerCharacter = req.TargetCharacterID
	}
	var dealID string
	err = tx.QueryRowContext(r.Context(), `INSERT INTO item_deals(mode,adventure_id,initiator_user_id,player_user_id,counterparty_user_id,player_character_id,counterparty_character_id)
VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id::text`, req.Mode, adventure, userID, dealPlayer, counterparty, playerCharacter, counterpartyCharacter).Scan(&dealID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать сделку")
		return
	}
	sourceSide := "player"
	sourceChar := req.SourceCharacterID
	sourceKind := "actor"
	targetChar := req.TargetCharacterID
	if req.Mode == "gm" {
		sourceSide = "gm"
		sourceChar = ""
		sourceKind = "catalog"
	}
	var snapshot, _ = json.Marshal([]itemDealLine{{SourceSide: sourceSide, SourceCharacterID: sourceChar, TargetCharacterID: targetChar, ItemUUID: req.ItemUUID, ItemName: req.ItemName, Quantity: req.Quantity, SourceKind: sourceKind}})
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO item_deal_revisions(deal_id,revision,proposer_user_id,snapshot) VALUES($1,1,$2,$3::jsonb)`, dealID, userID, string(snapshot)); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить первую редакцию")
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO item_deal_items(deal_id,revision,source_side,source_character_id,target_character_id,item_uuid,item_name,quantity,source_kind)
VALUES($1,1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8)`, dealID, sourceSide, sourceChar, targetChar, req.ItemUUID, req.ItemName, req.Quantity, sourceKind); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить предмет сделки")
		return
	}
	if err = h.writeItemDealEvent(r.Context(), tx, dealID, 1, userID, "created", map[string]any{"mode": req.Mode, "item_uuid": req.ItemUUID, "item_name": req.ItemName, "quantity": req.Quantity}); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит сделки")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось зафиксировать сделку")
		return
	}
	h.getItemDealByID(w, r, dealID, userID)
}

func nullString(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

func (h *Handler) listItemDeals(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.db.QueryContext(r.Context(), `SELECT id::text,mode,revision,status,created_at::text,expires_at::text FROM item_deals WHERE player_user_id=$1 OR counterparty_user_id=$1 OR initiator_user_id=$1 ORDER BY updated_at DESC LIMIT 50`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить сделки")
		return
	}
	defer rows.Close()
	type row struct {
		ID        string `json:"id"`
		Mode      string `json:"mode"`
		Revision  int    `json:"revision"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		ExpiresAt string `json:"expires_at"`
	}
	out := []row{}
	for rows.Next() {
		var v row
		if err := rows.Scan(&v.ID, &v.Mode, &v.Revision, &v.Status, &v.CreatedAt, &v.ExpiresAt); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать сделки")
			return
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать сделки")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deals": out})
}

func (h *Handler) getItemDeal(w http.ResponseWriter, r *http.Request, req itemDealRequest, userID string) {
	if !operationUUIDPattern.MatchString(req.DealID) {
		writeError(w, http.StatusBadRequest, "неверный UUID сделки")
		return
	}
	h.getItemDealByID(w, r, req.DealID, userID)
}
func (h *Handler) getItemDealByID(w http.ResponseWriter, r *http.Request, dealID, userID string) {
	var mode, status string
	var revision int
	var player, counterparty string
	err := h.db.QueryRowContext(r.Context(), `SELECT mode,status,revision,player_user_id::text,COALESCE(counterparty_user_id::text,'') FROM item_deals WHERE id=$1 AND (player_user_id=$2 OR counterparty_user_id=$2 OR initiator_user_id=$2)`, dealID, userID).Scan(&mode, &status, &revision, &player, &counterparty)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "сделка не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить сделку")
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `SELECT i.id::text,i.source_side,COALESCE(i.source_character_id::text,''),COALESCE(i.target_character_id::text,''),COALESCE(src.name,''),COALESCE(dst.name,''),i.item_uuid,i.item_name,i.quantity,i.source_kind FROM item_deal_items i LEFT JOIN characters src ON src.id=i.source_character_id LEFT JOIN characters dst ON dst.id=i.target_character_id WHERE i.deal_id=$1 AND i.revision=$2 ORDER BY i.created_at,i.id`, dealID, revision)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить позиции сделки")
		return
	}
	defer rows.Close()
	lines := []itemDealLine{}
	for rows.Next() {
		var l itemDealLine
		if err := rows.Scan(&l.ID, &l.SourceSide, &l.SourceCharacterID, &l.TargetCharacterID, &l.SourceCharacterName, &l.TargetCharacterName, &l.ItemUUID, &l.ItemName, &l.Quantity, &l.SourceKind); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать позиции сделки")
			return
		}
		lines = append(lines, l)
	}
	approvals := []string{}
	ar, err := h.db.QueryContext(r.Context(), `SELECT user_id::text FROM item_deal_approvals WHERE deal_id=$1 AND revision=$2 ORDER BY approved_at`, dealID, revision)
	if err == nil {
		for ar.Next() {
			var id string
			if ar.Scan(&id) == nil {
				approvals = append(approvals, id)
			}
		}
		ar.Close()
	}
	var initiator, expiresAt string
	_ = h.db.QueryRowContext(r.Context(), "SELECT initiator_user_id::text,expires_at::text FROM item_deals WHERE id=$1", dealID).Scan(&initiator, &expiresAt)
	writeJSON(w, http.StatusOK, map[string]any{"deal_id": dealID, "mode": mode, "status": status, "revision": revision, "initiator_user_id": initiator, "expires_at": expiresAt, "player_user_id": player, "counterparty_user_id": counterparty, "items": lines, "approved_by": approvals, "items_reserved": false, "remove_to_gm_enabled": false})
}

func (h *Handler) changeItemDealLine(w http.ResponseWriter, r *http.Request, req itemDealRequest, userID string, canManage bool, action string) {
	if !operationUUIDPattern.MatchString(req.DealID) || req.Revision < 1 {
		writeError(w, http.StatusBadRequest, "укажи сделку и текущую revision")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось изменить сделку")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var mode, status, playerUser, counterUser, initiator, playerCharacter string
	var counterCharacter, gm sql.NullString
	var current int
	err = tx.QueryRowContext(r.Context(), "SELECT d.mode,d.status,d.revision,d.player_user_id::text,COALESCE(d.counterparty_user_id::text,''),d.initiator_user_id::text,d.player_character_id::text,d.counterparty_character_id::text,a.gm_user_id::text FROM item_deals d LEFT JOIN adventures a ON a.id=d.adventure_id WHERE d.id=$1 FOR UPDATE OF d", req.DealID).Scan(&mode, &status, &current, &playerUser, &counterUser, &initiator, &playerCharacter, &counterCharacter, &gm)
	if err != nil {
		writeError(w, http.StatusNotFound, "сделка не найдена")
		return
	}
	if status != "negotiating" || current != req.Revision {
		writeError(w, http.StatusConflict, "сделка уже изменилась или закрыта; обнови карточку")
		return
	}
	side := ""
	if !itemDealEditAllowed(userID, initiator) {
		writeError(w, http.StatusForbidden, "изменять отправленное предложение может только его инициатор")
		return
	}
	if mode == "gm" && canManage && gm.Valid && gm.String == userID {
		side = "gm"
	} else if userID == playerUser {
		side = "player"
	} else if userID == counterUser {
		side = "counterparty"
	}
	if side == "" {
		writeError(w, http.StatusForbidden, "ты не являешься участником сделки")
		return
	}
	if action == "add" {
		if req.Quantity < 1 || req.Quantity > 999 || strings.TrimSpace(req.ItemUUID) == "" || strings.TrimSpace(req.ItemName) == "" || len(req.ItemUUID) > 512 || len(req.ItemName) > 256 {
			writeError(w, http.StatusBadRequest, "укажи предмет и количество от 1 до 999")
			return
		}
		sourceKind, sourceChar := "actor", strings.TrimSpace(req.SourceCharacterID)
		if mode == "gm" {
			switch side {
			case "gm":
				sourceKind, sourceChar = "catalog", ""
				if !strings.HasPrefix(req.ItemUUID, "Compendium.") && !strings.HasPrefix(req.ItemUUID, "Item.") {
					writeError(w, http.StatusBadRequest, "Мастер может добавить только Compendium/World Item")
					return
				}
			case "player":
				if !operationUUIDPattern.MatchString(sourceChar) || sourceChar != playerCharacter || !strings.HasPrefix(req.ItemUUID, "Actor.") {
					writeError(w, http.StatusBadRequest, "для предложения Мастеру укажи embedded Item UUID своего персонажа из этой сделки")
					return
				}
				var owner string
				if err = tx.QueryRowContext(r.Context(), "SELECT owner_user_id::text FROM characters WHERE id=$1 AND status='active'", sourceChar).Scan(&owner); err != nil {
					writeError(w, http.StatusNotFound, "персонаж-источник недоступен")
					return
				}
				if owner != userID {
					writeError(w, http.StatusForbidden, "можно предлагать только предметы собственного персонажа")
					return
				}
			default:
				writeError(w, http.StatusForbidden, "эта сторона не может добавлять позиции в сделку с Мастером")
				return
			}
		} else {
			if !operationUUIDPattern.MatchString(sourceChar) || !strings.HasPrefix(req.ItemUUID, "Actor.") {
				writeError(w, http.StatusBadRequest, "для обмена нужен embedded Item UUID и персонаж-источник")
				return
			}
			var owner string
			if err = tx.QueryRowContext(r.Context(), "SELECT owner_user_id::text FROM characters WHERE id=$1 AND status='active'", sourceChar).Scan(&owner); err != nil {
				writeError(w, http.StatusNotFound, "персонаж-источник недоступен")
				return
			}
			if owner != userID {
				writeError(w, http.StatusForbidden, "можно предлагать только предметы собственного персонажа")
				return
			}
		}
		target, targetValid := itemDealLineTarget(mode, side, req.TargetCharacterID, playerCharacter, counterCharacter)
		if !targetValid {
			writeError(w, http.StatusBadRequest, "неверно задано направление передачи предмета")
			return
		}
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO item_deal_revisions(deal_id,revision,proposer_user_id,snapshot) VALUES($1,$2,$3,'[]'::jsonb)", req.DealID, current+1, userID); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось создать revision")
			return
		}
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO item_deal_items(deal_id,revision,source_side,source_character_id,target_character_id,item_uuid,item_name,quantity,source_kind) SELECT deal_id,$2,source_side,source_character_id,target_character_id,item_uuid,item_name,quantity,source_kind FROM item_deal_items WHERE deal_id=$1 AND revision=$3", req.DealID, current+1, current); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось перенести позиции")
			return
		}
		_, err = tx.ExecContext(r.Context(), "INSERT INTO item_deal_items(deal_id,revision,source_side,source_character_id,target_character_id,item_uuid,item_name,quantity,source_kind) VALUES($1,$2,$3,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,$6,$7,$8,$9)", req.DealID, current+1, side, sourceChar, target, req.ItemUUID, req.ItemName, req.Quantity, sourceKind)
	} else {
		if !operationUUIDPattern.MatchString(req.LineID) {
			writeError(w, http.StatusBadRequest, "неверная позиция сделки")
			return
		}
		if action == "quantity" && (req.Quantity < 1 || req.Quantity > 999) {
			writeError(w, http.StatusBadRequest, "количество должно быть от 1 до 999")
			return
		}
		var exists bool
		if err = tx.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM item_deal_items WHERE id=$1 AND deal_id=$2 AND revision=$3 AND source_side=$4)", req.LineID, req.DealID, current, side).Scan(&exists); err != nil || !exists {
			writeError(w, http.StatusForbidden, "позиция отсутствует или принадлежит другой стороне")
			return
		}
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO item_deal_revisions(deal_id,revision,proposer_user_id,snapshot) VALUES($1,$2,$3,'[]'::jsonb)", req.DealID, current+1, userID); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось создать revision")
			return
		}
		_, err = tx.ExecContext(r.Context(), "INSERT INTO item_deal_items(deal_id,revision,source_side,source_character_id,target_character_id,item_uuid,item_name,quantity,source_kind) SELECT deal_id,$2,source_side,source_character_id,target_character_id,item_uuid,item_name,CASE WHEN id=$3 AND $4='quantity' THEN $5 ELSE quantity END,source_kind FROM item_deal_items WHERE deal_id=$1 AND revision=$6 AND (id<>$3 OR $4<>'remove')", req.DealID, current+1, req.LineID, action, req.Quantity, current)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "не удалось изменить позицию сделки")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE item_deals SET revision=revision+1,updated_at=now() WHERE id=$1 AND revision=$2", req.DealID, current); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить revision")
		return
	}
	if err = h.writeItemDealEvent(r.Context(), tx, req.DealID, current+1, userID, action, map[string]any{"line_id": req.LineID, "item_uuid": req.ItemUUID, "quantity": req.Quantity}); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось зафиксировать revision")
		return
	}
	h.getItemDealByID(w, r, req.DealID, userID)
}

func itemDealLineTarget(mode, side, requested, playerCharacter string, counterCharacter sql.NullString) (string, bool) {
	if mode == "gm" && side == "player" {
		return "", strings.TrimSpace(requested) == ""
	}
	target := strings.TrimSpace(requested)
	if target == "" {
		if side == "counterparty" {
			target = playerCharacter
		} else if counterCharacter.Valid {
			target = counterCharacter.String
		} else {
			target = playerCharacter
		}
	}
	return target, operationUUIDPattern.MatchString(target)
}

func (h *Handler) approveItemDeal(w http.ResponseWriter, r *http.Request, req itemDealRequest, userID string, canManage bool) {
	if !operationUUIDPattern.MatchString(req.DealID) || req.Revision < 1 {
		writeError(w, http.StatusBadRequest, "укажи сделку и revision")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подтвердить сделку")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var mode, status, player, counter string
	var revision int
	var gm sql.NullString
	err = tx.QueryRowContext(r.Context(), `SELECT d.mode,d.status,d.revision,d.player_user_id::text,COALESCE(d.counterparty_user_id::text,''),a.gm_user_id::text FROM item_deals d LEFT JOIN adventures a ON a.id=d.adventure_id WHERE d.id=$1 FOR UPDATE OF d`, req.DealID).Scan(&mode, &status, &revision, &player, &counter, &gm)
	if err != nil || status != "negotiating" || revision != req.Revision {
		writeError(w, http.StatusConflict, "сделка не найдена, закрыта или revision устарела")
		return
	}
	participant := userID == player || userID == counter || (mode == "gm" && canManage && canManagePlaceholder(gm, userID))
	if !participant {
		writeError(w, http.StatusForbidden, "подтвердить сделку может только её участник")
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO item_deal_approvals(deal_id,revision,user_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, req.DealID, revision, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить подтверждение")
		return
	}
	count := 0
	err = tx.QueryRowContext(r.Context(), `SELECT count(*) FROM item_deal_approvals WHERE deal_id=$1 AND revision=$2`, req.DealID, revision).Scan(&count)
	needed := 2
	if mode == "gm" {
		needed = 2
	}
	next := "negotiating"
	if count >= needed {
		next = "agreed"
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE item_deals SET status=$2,updated_at=now() WHERE id=$1`, req.DealID, next); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить статус")
		return
	}
	if err = h.writeItemDealEvent(r.Context(), tx, req.DealID, revision, userID, "approved", map[string]any{"approvals": count, "status": next}); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось зафиксировать подтверждение")
		return
	}
	h.getItemDealByID(w, r, req.DealID, userID)
}

func canManagePlaceholder(gm sql.NullString, userID string) bool {
	return gm.Valid && gm.String == userID
}

func (h *Handler) transitionItemDeal(w http.ResponseWriter, r *http.Request, req itemDealRequest, userID string, canManage bool, status string) {
	if !operationUUIDPattern.MatchString(req.DealID) || req.Revision < 1 {
		writeError(w, http.StatusBadRequest, "укажи сделку и текущую revision")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось изменить статус сделки")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var player, counter, mode string
	var revision int
	var gm sql.NullString
	err = tx.QueryRowContext(r.Context(), `
SELECT d.mode, d.revision, d.player_user_id::text,
       COALESCE(d.counterparty_user_id::text, ''), a.gm_user_id::text
FROM item_deals d
LEFT JOIN adventures a ON a.id = d.adventure_id
WHERE d.id = $1 AND d.status = 'negotiating' AND d.expires_at > now()
FOR UPDATE OF d`, req.DealID).Scan(&mode, &revision, &player, &counter, &gm)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "активная сделка не найдена или срок её действия истёк")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить сделку")
		return
	}
	if revision != req.Revision {
		writeError(w, http.StatusConflict, "revision сделки изменилась; обнови карточку")
		return
	}
	if !itemDealTransitionAllowed(mode, userID, player, counter, gm, canManage) {
		writeError(w, http.StatusForbidden, "изменить статус сделки может только её участник")
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE item_deals SET status = $2, updated_at = now() WHERE id = $1 AND revision = $3`, req.DealID, status, revision); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить сделку")
		return
	}
	if err = h.writeItemDealEvent(r.Context(), tx, req.DealID, revision, userID, status, map[string]any{}); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось зафиксировать сделку")
		return
	}
	h.getItemDealByID(w, r, req.DealID, userID)
}

func itemDealTransitionAllowed(mode, userID, player, counter string, gm sql.NullString, canManage bool) bool {
	if userID == player || (counter != "" && userID == counter) {
		return true
	}
	return mode == "gm" && canManage && gm.Valid && gm.String == userID
}

func (h *Handler) writeItemDealEvent(ctx context.Context, tx *sql.Tx, dealID string, revision int, userID, event string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO item_deal_audit(deal_id,revision,event_type,actor_user_id,payload) VALUES($1,$2,$3,NULLIF($4,'')::uuid,$5::jsonb)`, dealID, revision, event, userID, string(raw)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO item_deal_outbox(deal_id,revision,event_type,payload) VALUES($1,$2,$3,$4::jsonb)`, dealID, revision, event, string(raw))
	return err
}

func itemDealEditAllowed(userID, initiatorUserID string) bool {
	return userID != "" && userID == initiatorUserID
}
