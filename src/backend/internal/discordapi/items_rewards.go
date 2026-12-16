package discordapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/alex-jienexa/foundry-marches/internal/characters"
	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/pf2e"
)

var operationUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type itemActorGateway interface {
	GetActorSnapshot(context.Context, string, string) ([]byte, error)
}

type itemWriter interface {
	GiveItem(context.Context, string, string, string, int) error
}

type itemTargetsRequest struct {
	identityRequest
	AdventureID string `json:"adventure_id,omitempty"`
}

type itemInventoryRequest struct {
	identityRequest
	CharacterID string `json:"character_id,omitempty"`
	ActorUUID   string `json:"actor_uuid,omitempty"`
}

type itemGiveRequest struct {
	identityRequest
	AdventureID       string `json:"adventure_id"`
	OperationID       string `json:"operation_id"`
	TargetCharacterID string `json:"target_character_id"`
	SourceCharacterID string `json:"source_character_id,omitempty"`
	ItemUUID          string `json:"item_uuid"`
	Quantity          int    `json:"quantity"`
}

type itemTransferActor struct {
	UUID string
	Type string
}

type itemSnapshotDocument struct {
	ID    string              `json:"_id"`
	Type  string              `json:"type"`
	Items []itemSnapshotEntry `json:"items"`
}

type itemSnapshotEntry struct {
	ID     string                     `json:"_id"`
	Name   string                     `json:"name"`
	Type   string                     `json:"type"`
	System map[string]json.RawMessage `json:"system"`
	Stats  struct {
		CompendiumSource string `json:"compendiumSource"`
	} `json:"_stats"`
	Flags map[string]json.RawMessage `json:"flags"`
}

func (h *Handler) authorizeItemGM(w http.ResponseWriter, ctx context.Context, req identityRequest) (string, bool) {
	userID, canManage, ok := h.authorizeCharacterRead(w, ctx, req)
	if !ok {
		return "", false
	}
	if !canManage {
		writeError(w, http.StatusForbidden, "недостаточно прав: требуется foundry.manage")
		return "", false
	}
	return userID, true
}

func (h *Handler) itemTargets(w http.ResponseWriter, r *http.Request) {
	var req itemTargetsRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorizeItemGM(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}

	req.AdventureID = strings.TrimSpace(req.AdventureID)
	if req.AdventureID != "" {
		if !operationUUIDPattern.MatchString(req.AdventureID) {
			writeError(w, http.StatusBadRequest, "некорректный UUID приключения")
			return
		}
		var adventureGM string
		err := h.db.QueryRowContext(r.Context(), `
SELECT COALESCE(a.gm_user_id::text,'')
FROM adventures a
JOIN application_state st ON st.singleton_id = 1 AND st.active_campaign_id = a.campaign_id
WHERE a.id = $1
`, req.AdventureID).Scan(&adventureGM)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось проверить приключение")
			return
		}
		if adventureGM != userID {
			writeError(w, http.StatusForbidden, "получателей награды может выбирать только мастер этого приключения")
			return
		}
	}

	rows, err := h.db.QueryContext(r.Context(), `
SELECT c.id::text, c.name, c.status, fa.actor_uuid
FROM foundry_actors fa
JOIN characters c ON c.id = fa.character_id
WHERE fa.world_id = $1
  AND c.status <> 'archived'
  AND fa.snapshot->>'type' IN ('character','npc')
  AND (
    NULLIF($2, '') IS NULL
    OR fa.snapshot->>'type' = 'npc'
    OR EXISTS (
      SELECT 1
      FROM adventure_signups s
      WHERE s.adventure_id = NULLIF($2, '')::uuid
        AND s.character_id = c.id
        AND s.state = 'confirmed'
    )
  )
ORDER BY c.name
LIMIT 200
`, h.worldID, req.AdventureID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить список персонажей с привязанными Actor")
		return
	}
	defer rows.Close()
	type target struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Status    string `json:"status"`
		ActorUUID string `json:"actor_uuid"`
	}
	targets := make([]target, 0)
	for rows.Next() {
		var item target
		if err := rows.Scan(&item.ID, &item.Name, &item.Status, &item.ActorUUID); err != nil {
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

func (h *Handler) itemInventory(w http.ResponseWriter, r *http.Request) {
	var req itemInventoryRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, canManage, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	req.CharacterID = strings.TrimSpace(req.CharacterID)
	req.ActorUUID = strings.TrimSpace(req.ActorUUID)
	if req.CharacterID == "" && req.ActorUUID != "" {
		if !strings.HasPrefix(req.ActorUUID, "Actor.") {
			writeError(w, http.StatusBadRequest, "некорректный actor_uuid")
			return
		}
		if err := h.db.QueryRowContext(r.Context(), `
SELECT c.id::text
FROM foundry_actors fa
JOIN characters c ON c.id=fa.character_id
WHERE fa.world_id=$1 AND fa.actor_uuid=$2 AND c.status='active'
`, h.worldID, req.ActorUUID).Scan(&req.CharacterID); err != nil {
			writeError(w, http.StatusNotFound, "персонаж не найден")
			return
		}
	}
	if req.CharacterID == "" {
		writeError(w, http.StatusBadRequest, "character_id или actor_uuid обязателен")
		return
	}
	if h.itemGateway == nil {
		writeError(w, http.StatusServiceUnavailable, "чтение инвентаря Foundry временно недоступно")
		return
	}
	var owner string
	if err := h.db.QueryRowContext(r.Context(), "SELECT COALESCE(owner_user_id::text, '') FROM characters WHERE id=$1 AND status='active'", req.CharacterID).Scan(&owner); err != nil {
		writeError(w, http.StatusNotFound, "персонаж не найден")
		return
	}
	if owner != userID && !canManage {
		writeError(w, http.StatusForbidden, "просматривать инвентарь можно только своего персонажа")
		return
	}
	actor, err := h.resolveItemActor(r.Context(), req.CharacterID)
	if err != nil {
		writeItemActorError(w, err)
		return
	}
	snapshot, err := h.itemGateway.GetActorSnapshot(r.Context(), h.worldID, actor.UUID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "не удалось получить актуальный инвентарь Actor из Foundry")
		return
	}
	var document itemSnapshotDocument
	if err := json.Unmarshal(snapshot, &document); err != nil || document.ID == "" || document.Type != actor.Type || actor.UUID != "Actor."+document.ID {
		writeError(w, http.StatusBadGateway, "Foundry вернул некорректный Actor snapshot")
		return
	}
	items := make([]map[string]any, 0, len(document.Items))
	for _, item := range document.Items {
		uuid := actor.UUID + ".Item." + item.ID
		decoded, decodeErr := pf2e.DecodeItem(mustJSON(item))
		// Actor.items contains feats, ancestry, heritage, class features and
		// other embedded documents as well as carried gear. The inventory
		// command is deliberately limited to the PF2e equipment projection.
		if decodeErr != nil || decoded.Character.Category != pf2e.ItemCategoryEquipment {
			continue
		}
		var image, quantity, level, category, slug, compendiumSource any
		image = decoded.Foundry.Image
		quantity = decoded.Character.Quantity
		level = decoded.Character.Level
		category = decoded.Character.Category
		slug = decoded.Character.Slug
		compendiumSource = decoded.Character.CompendiumSource
		items = append(items, map[string]any{
			"uuid": uuid, "id": item.ID, "name": item.Name, "type": item.Type,
			"image": image, "quantity": quantity, "level": level, "category": category,
			"slug": slug, "compendium_source": compendiumSource,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"character_id": req.CharacterID, "actor_uuid": actor.UUID, "actor_type": actor.Type, "items": items})
}

func mustJSON(value any) []byte {
	encoded, _ := json.Marshal(value)
	return encoded
}

func itemGrantQuantitySupported(item *pf2e.DecodedItem, quantity int, fromActor bool) bool {
	if item == nil || quantity < 1 || quantity > 999 {
		return false
	}
	return fromActor || item.Character.Quantity != nil || quantity == 1
}

func (h *Handler) giveAdventureItem(w http.ResponseWriter, r *http.Request) {
	var req itemGiveRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorizeItemGM(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.OperationID = strings.TrimSpace(req.OperationID)
	req.TargetCharacterID = strings.TrimSpace(req.TargetCharacterID)
	req.SourceCharacterID = strings.TrimSpace(req.SourceCharacterID)
	req.ItemUUID = strings.TrimSpace(req.ItemUUID)
	if !operationUUIDPattern.MatchString(req.OperationID) || (req.AdventureID != "" && !operationUUIDPattern.MatchString(req.AdventureID)) ||
		!operationUUIDPattern.MatchString(req.TargetCharacterID) || (req.SourceCharacterID != "" && !operationUUIDPattern.MatchString(req.SourceCharacterID)) ||
		req.Quantity < 1 || req.Quantity > 999 || len(req.ItemUUID) > 512 {
		writeError(w, http.StatusBadRequest, "проверь UUID операции, приключения, персонажа, предмет и количество (1–999)")
		return
	}
	if h.itemWriter == nil || h.itemGateway == nil || h.itemDetail == nil {
		writeError(w, http.StatusServiceUnavailable, "выдача предметов Foundry временно недоступна")
		return
	}

	if req.AdventureID != "" {
		var adventureGM string
		err := h.db.QueryRowContext(r.Context(), `
SELECT COALESCE(a.gm_user_id::text,'')
FROM adventures a
JOIN application_state st ON st.singleton_id = 1 AND st.active_campaign_id = a.campaign_id
WHERE a.id = $1
`, req.AdventureID).Scan(&adventureGM)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось проверить приключение")
			return
		}
		if adventureGM != userID {
			writeError(w, http.StatusForbidden, "выдавать награды может только мастер этого приключения")
			return
		}
	}

	target, err := h.resolveItemActor(r.Context(), req.TargetCharacterID)
	if err != nil {
		writeItemActorError(w, err)
		return
	}
	if req.AdventureID != "" && target.Type == "character" {
		var confirmed bool
		err := h.db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM adventure_signups WHERE adventure_id=$1 AND character_id=$2 AND state='confirmed')", req.AdventureID, req.TargetCharacterID).Scan(&confirmed)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось проверить участие персонажа в приключении")
			return
		}
		if !confirmed {
			writeError(w, http.StatusForbidden, "получатель не является подтверждённым участником этого приключения")
			return
		}
	}
	if req.SourceCharacterID == "" && strings.HasPrefix(req.ItemUUID, "Actor.") {
		writeError(w, http.StatusBadRequest, "для предмета из инвентаря необходимо выбрать персонажа-источник")
		return
	}
	if req.SourceCharacterID != "" && !strings.HasPrefix(req.ItemUUID, "Actor.") {
		writeError(w, http.StatusBadRequest, "предмет из инвентаря должен иметь Actor Item UUID")
		return
	}
	var source itemTransferActor
	if req.SourceCharacterID != "" {
		source, err = h.resolveItemActor(r.Context(), req.SourceCharacterID)
		if err != nil {
			writeItemActorError(w, err)
			return
		}
		if source.UUID == target.UUID || !strings.HasPrefix(req.ItemUUID, source.UUID+".Item.") {
			writeError(w, http.StatusBadRequest, "UUID предмета не принадлежит выбранному Actor-источнику")
			return
		}
	}

	item, err := h.itemDetail.GetItem(r.Context(), req.ItemUUID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "предмет не найден в Foundry или его UUID некорректен")
		return
	}
	// Fail closed: only PF2e documents explicitly classified as equipment may
	// enter a character inventory through the reward/transfer path.
	if item.Character.Category != pf2e.ItemCategoryEquipment {
		writeError(w, http.StatusUnprocessableEntity, "выдавать можно только предметы категории equipment")
		return
	}
	if !itemGrantQuantitySupported(item, req.Quantity, req.SourceCharacterID != "") {
		writeError(w, http.StatusUnprocessableEntity, "для предмета без подтверждённого поля количества безопасно поддерживается только 1 экземпляр")
		return
	}
	itemID := foundryItemDocumentID(req.ItemUUID)
	if itemID == "" {
		writeError(w, http.StatusBadRequest, "неподдерживаемый UUID предмета")
		return
	}

	targetBefore, err := h.itemGateway.GetActorSnapshot(r.Context(), h.worldID, target.UUID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "не удалось прочитать инвентарь получателя до выдачи")
		return
	}
	var sourceBefore []byte
	if req.SourceCharacterID != "" {
		sourceBefore, err = h.itemGateway.GetActorSnapshot(r.Context(), h.worldID, source.UUID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "не удалось прочитать инвентарь источника до передачи")
			return
		}
		beforeQty, exists, quantityKnown := itemQuantity(sourceBefore, itemID, req.ItemUUID)
		if !exists || (quantityKnown && beforeQty < req.Quantity) || (!quantityKnown && req.Quantity != 1) {
			writeError(w, http.StatusConflict, "в инвентаре источника недостаточно предметов или количество нельзя проверить")
			return
		}
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать операцию награды")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var existing struct {
		AdventureID, TargetID, SourceID, ItemUUID, Status, InitiatedBy string
		Quantity                                                       int
	}
	err = tx.QueryRowContext(r.Context(), `
INSERT INTO adventure_reward_operations (
  operation_id, adventure_id, target_character_id, source_character_id,
  target_actor_uuid, source_actor_uuid, item_uuid, item_name, quantity, initiated_by, status
) VALUES ($1,NULLIF($2,'')::uuid,$3,NULLIF($4,'')::uuid,$5,NULLIF($6,''),$7,$8,$9,$10,'processing')
ON CONFLICT (operation_id) DO NOTHING
RETURNING COALESCE(adventure_id::text,''), target_character_id::text, COALESCE(source_character_id::text,''), item_uuid, status, initiated_by::text, quantity
`, req.OperationID, req.AdventureID, req.TargetCharacterID, req.SourceCharacterID,
		target.UUID, source.UUID, req.ItemUUID, item.Foundry.Name, req.Quantity, userID).
		Scan(&existing.AdventureID, &existing.TargetID, &existing.SourceID, &existing.ItemUUID, &existing.Status, &existing.InitiatedBy, &existing.Quantity)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(r.Context(), `
SELECT COALESCE(adventure_id::text,''), target_character_id::text, COALESCE(source_character_id::text,''), item_uuid, status, initiated_by::text, quantity
FROM adventure_reward_operations WHERE operation_id = $1 FOR UPDATE
`, req.OperationID).Scan(&existing.AdventureID, &existing.TargetID, &existing.SourceID, &existing.ItemUUID, &existing.Status, &existing.InitiatedBy, &existing.Quantity)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось проверить idempotency операции")
			return
		}
		if existing.AdventureID != req.AdventureID || existing.TargetID != req.TargetCharacterID ||
			existing.SourceID != req.SourceCharacterID || existing.ItemUUID != req.ItemUUID || existing.Quantity != req.Quantity || existing.InitiatedBy != userID {
			writeError(w, http.StatusConflict, "operation_id уже использован для другой выдачи")
			return
		}
		_ = tx.Rollback()
		statusCode := http.StatusAccepted
		if existing.Status == "delivered" {
			statusCode = http.StatusOK
		}
		writeJSON(w, statusCode, map[string]any{"operation_id": req.OperationID, "status": existing.Status, "verified": existing.Status == "delivered", "replayed": true})
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить операцию награды")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log (actor_user_id, actor_kind, action, entity_type, entity_id, new_value, result)
VALUES ($1,'user',CASE WHEN $3='' THEN 'item.transfer.requested' ELSE 'adventure.reward.requested' END,'adventure_reward_operation',$2,
        jsonb_build_object('adventure_id',NULLIF($3,''),'target_character_id',$4::text,'source_character_id',NULLIF($5,''),
                          'target_actor_uuid',$6::text,'source_actor_uuid',NULLIF($7,''),'item_uuid',$8::text,
                          'quantity',$9::integer,'status','processing'),'pending')
`, userID, req.OperationID, req.AdventureID, req.TargetCharacterID, req.SourceCharacterID,
		target.UUID, source.UUID, req.ItemUUID, req.Quantity); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит операции награды")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось зафиксировать операцию награды")
		return
	}

	fromUUID := ""
	if req.SourceCharacterID != "" {
		fromUUID = source.UUID
	}
	if err := h.itemWriter.GiveItem(r.Context(), fromUUID, target.UUID, req.ItemUUID, req.Quantity); err != nil {
		log.Printf("Foundry item operation needs review: operation=%s stage=relay_give error=%q", req.OperationID, err)
		h.finishRewardOperation(r.Context(), req.OperationID, "needs_review", map[string]any{"error": err.Error(), "stage": "relay_give"}, err.Error())
		writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "reason_code": "relay_give", "message": "Relay не подтвердил команду передачи; проверь оба инвентаря в Foundry"})
		return
	}

	targetAfter, err := h.itemGateway.GetActorSnapshot(r.Context(), h.worldID, target.UUID)
	if err != nil {
		log.Printf("Foundry item operation needs review: operation=%s stage=target_read_back error=%q", req.OperationID, err)
		h.finishRewardOperation(r.Context(), req.OperationID, "needs_review", map[string]any{"error": err.Error(), "stage": "target_read_back"}, "read-back получателя недоступен")
		writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "reason_code": "target_read_back", "message": "не удалось прочитать инвентарь получателя после передачи"})
		return
	}
	verified := itemQuantityIncreaseVerified(targetBefore, targetAfter, itemID, req.ItemUUID, req.Quantity)
	if req.SourceCharacterID != "" {
		identity, identityOK := itemIdentityFromSnapshot(sourceBefore, itemID)
		verified = identityOK && itemQuantityIncreaseVerifiedByIdentity(targetBefore, targetAfter, identity, req.Quantity)
	}
	if !verified {
		log.Printf("Foundry item operation needs review: operation=%s stage=target_read_back reason=quantity_delta_mismatch source=%t item_id=%s quantity=%d",
			req.OperationID, req.SourceCharacterID != "", itemID, req.Quantity)
		h.finishRewardOperation(r.Context(), req.OperationID, "needs_review", map[string]any{"read_back": "target_mismatch", "stage": "target_read_back"}, "read-back не подтвердил ожидаемое количество предмета")
		writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "reason_code": "target_mismatch", "message": "получатель: Foundry не подтвердил увеличение количества предмета; требуется сверка инвентарей"})
		return
	}

	var sourceAfter []byte
	if req.SourceCharacterID != "" {
		sourceAfter, err = h.itemGateway.GetActorSnapshot(r.Context(), h.worldID, source.UUID)
		if err != nil {
			log.Printf("Foundry item operation needs review: operation=%s stage=source_read_back error=%q", req.OperationID, err)
			h.finishRewardOperation(r.Context(), req.OperationID, "needs_review", map[string]any{"read_back": "source_unavailable", "stage": "source_read_back"}, "read-back источника недоступен")
			writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "reason_code": "source_read_back", "message": "не удалось прочитать инвентарь источника после передачи"})
			return
		}
		sourceVerified := itemQuantityDecreaseVerified(sourceBefore, sourceAfter, itemID, req.ItemUUID, req.Quantity)
		if !sourceVerified {
			log.Printf("Foundry item operation needs review: operation=%s stage=source_read_back reason=quantity_delta_mismatch item_id=%s quantity=%d",
				req.OperationID, itemID, req.Quantity)
			h.finishRewardOperation(r.Context(), req.OperationID, "needs_review", map[string]any{"read_back": "source_mismatch", "stage": "source_read_back"}, "read-back не подтвердил списание у источника")
			writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "reason_code": "source_mismatch", "message": "источник: Foundry не подтвердил уменьшение количества предмета; требуется сверка инвентарей"})
			return
		}
	}

	var syncErrors []string
	if syncer, ok := h.syncer.(interface {
		SyncActorSnapshot(context.Context, string, json.RawMessage) (characters.FoundryDiscoveryDisposition, error)
	}); ok {
		if _, syncErr := syncer.SyncActorSnapshot(r.Context(), target.UUID, json.RawMessage(targetAfter)); syncErr != nil {
			syncErrors = append(syncErrors, "target: "+syncErr.Error())
		}
		if len(sourceAfter) > 0 {
			if _, syncErr := syncer.SyncActorSnapshot(r.Context(), source.UUID, json.RawMessage(sourceAfter)); syncErr != nil {
				syncErrors = append(syncErrors, "source: "+syncErr.Error())
			}
		}
	}
	result := map[string]any{"verified": true, "target_actor_uuid": target.UUID}
	if len(syncErrors) > 0 {
		result["mirror_sync_errors"] = syncErrors
	}
	if err := h.finishRewardOperation(r.Context(), req.OperationID, "delivered", result, ""); err != nil {
		writeJSON(w, http.StatusAccepted, map[string]any{"operation_id": req.OperationID, "status": "needs_review", "message": "Foundry read-back подтверждён, но журнал операции не удалось зафиксировать; требуется проверка мастером"})
		return
	}
	chatLogStatus, chatMessageID := h.publishItemOperationChatLog(r.Context(), req, item.Foundry.Name)
	writeJSON(w, http.StatusOK, map[string]any{
		"operation_id": req.OperationID, "status": "delivered", "verified": true,
		"mirror_sync_errors": syncErrors, "chat_log_status": chatLogStatus, "chat_message_id": chatMessageID,
	})
}

func (h *Handler) finishRewardOperation(ctx context.Context, operationID, status string, result map[string]any, message string) error {
	encoded, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode reward operation result: %w", err)
	}
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin reward operation finalization: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	update, err := tx.ExecContext(ctx, "UPDATE adventure_reward_operations SET status=$2, result=$3::jsonb, error_message=NULLIF($4,''), updated_at=now() WHERE operation_id=$1", operationID, status, string(encoded), message)
	if err != nil {
		return fmt.Errorf("update reward operation status: %w", err)
	}
	affected, err := update.RowsAffected()
	if err != nil || affected != 1 {
		return fmt.Errorf("reward operation finalization affected %d rows: %v", affected, err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit_log (actor_user_id, actor_kind, action, entity_type, entity_id, new_value, result)
SELECT initiated_by, 'user',
       CASE WHEN adventure_id IS NULL THEN 'item.transfer.result' ELSE 'adventure.reward.result' END,
       'adventure_reward_operation', operation_id::text, $2::jsonb, $3
FROM adventure_reward_operations WHERE operation_id=$1`, operationID, string(encoded), status)
	if err != nil {
		return fmt.Errorf("write reward operation result audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit reward operation finalization: %w", err)
	}
	return nil
}

func (h *Handler) adventureRewards(w http.ResponseWriter, r *http.Request) {
	var req struct {
		identityRequest
		AdventureID string `json:"adventure_id"`
	}
	if !decodeRequest(w, r, &req) {
		return
	}
	if !operationUUIDPattern.MatchString(req.AdventureID) {
		writeError(w, http.StatusBadRequest, "неверный UUID приключения")
		return
	}
	_, ok := h.authorizeItemGM(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	err := h.db.QueryRowContext(r.Context(), `
SELECT a.id::text
FROM adventures a JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
WHERE a.id=$1
`, req.AdventureID).Scan(new(string))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить приключение")
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT operation_id::text, target_character_id::text, COALESCE(source_character_id::text,''),
       item_uuid, item_name, quantity, status, result, error_message, initiated_by::text, created_at
FROM adventure_reward_operations
WHERE adventure_id=$1
ORDER BY created_at DESC
LIMIT 100
`, req.AdventureID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить историю наград")
		return
	}
	defer rows.Close()
	type reward struct {
		OperationID string          `json:"operation_id"`
		TargetID    string          `json:"target_character_id"`
		SourceID    string          `json:"source_character_id,omitempty"`
		ItemUUID    string          `json:"item_uuid"`
		ItemName    string          `json:"item_name"`
		Quantity    int             `json:"quantity"`
		Status      string          `json:"status"`
		Result      json.RawMessage `json:"result"`
		Error       string          `json:"error,omitempty"`
		InitiatedBy string          `json:"initiated_by"`
		CreatedAt   string          `json:"created_at"`
	}
	rewards := make([]reward, 0)
	for rows.Next() {
		var item reward
		var createdAt interface{ String() string }
		_ = createdAt
		var timestamp string
		if err := rows.Scan(&item.OperationID, &item.TargetID, &item.SourceID, &item.ItemUUID, &item.ItemName,
			&item.Quantity, &item.Status, &item.Result, &item.Error, &item.InitiatedBy, &timestamp); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать историю наград")
			return
		}
		item.CreatedAt = timestamp
		rewards = append(rewards, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать историю наград")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rewards": rewards})
}

func (h *Handler) resolveItemActor(ctx context.Context, characterID string) (itemTransferActor, error) {
	var actor itemTransferActor
	err := h.db.QueryRowContext(ctx, `
SELECT fa.actor_uuid, fa.snapshot->>'type'
FROM foundry_actors fa
JOIN characters c ON c.id=fa.character_id
WHERE fa.world_id=$1 AND fa.character_id=$2 AND c.status <> 'archived'
`, h.worldID, characterID).Scan(&actor.UUID, &actor.Type)
	if errors.Is(err, sql.ErrNoRows) {
		return actor, characters.ErrActorNotLinked
	}
	if err != nil {
		return actor, err
	}
	if actor.Type != "character" && actor.Type != "npc" {
		return actor, fmt.Errorf("unsupported Actor type %q", actor.Type)
	}
	return actor, nil
}

func writeItemActorError(w http.ResponseWriter, err error) {
	if errors.Is(err, characters.ErrActorNotLinked) {
		writeError(w, http.StatusNotFound, "персонаж не связан с Actor Foundry")
		return
	}
	writeError(w, http.StatusBadGateway, "не удалось проверить Actor Foundry")
}

func foundryItemDocumentID(uuid string) string {
	parts := strings.Split(uuid, ".")
	if len(parts) < 2 {
		return ""
	}
	if parts[0] == "Item" && len(parts) == 2 && parts[1] != "" {
		return parts[1]
	}
	if (parts[0] == "Actor" && len(parts) == 4 || parts[0] == "Compendium" && len(parts) >= 5) &&
		parts[len(parts)-2] == "Item" && parts[len(parts)-1] != "" {
		return parts[len(parts)-1]
	}
	return ""
}

type itemTransferIdentity struct {
	Name string
	Type string
	Slug string
}

func itemIdentityFromSnapshot(snapshot []byte, itemID string) (itemTransferIdentity, bool) {
	var actor itemSnapshotDocument
	if err := json.Unmarshal(snapshot, &actor); err != nil {
		return itemTransferIdentity{}, false
	}
	for _, item := range actor.Items {
		if item.ID != itemID || strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.Type) == "" {
			continue
		}
		var slug string
		if raw := item.System["slug"]; len(raw) > 0 {
			_ = json.Unmarshal(raw, &slug)
		}
		return itemTransferIdentity{Name: item.Name, Type: item.Type, Slug: strings.TrimSpace(slug)}, true
	}
	return itemTransferIdentity{}, false
}

func itemQuantityForIdentity(snapshot []byte, identity itemTransferIdentity) (int, bool, bool) {
	var actor itemSnapshotDocument
	if err := json.Unmarshal(snapshot, &actor); err != nil || identity.Name == "" || identity.Type == "" {
		return 0, false, false
	}
	total, found := 0, false
	for _, item := range actor.Items {
		if item.Type != identity.Type {
			continue
		}
		matches := item.Name == identity.Name
		if identity.Slug != "" {
			var slug string
			if raw := item.System["slug"]; len(raw) > 0 {
				_ = json.Unmarshal(raw, &slug)
			}
			matches = strings.TrimSpace(slug) == identity.Slug
		}
		if !matches {
			continue
		}
		found = true
		raw, exists := item.System["quantity"]
		if !exists {
			total++
			continue
		}
		var quantity int
		if err := json.Unmarshal(raw, &quantity); err != nil {
			var nested struct {
				Value int `json:"value"`
			}
			if json.Unmarshal(raw, &nested) != nil {
				return 0, true, false
			}
			quantity = nested.Value
		}
		total += quantity
	}
	return total, found, true
}

func itemQuantityIncreaseVerifiedByIdentity(before, after []byte, identity itemTransferIdentity, quantity int) bool {
	if quantity < 1 {
		return false
	}
	beforeQty, beforeExists, beforeKnown := itemQuantityForIdentity(before, identity)
	afterQty, afterExists, afterKnown := itemQuantityForIdentity(after, identity)
	if !afterExists || !afterKnown || (beforeExists && !beforeKnown) {
		return false
	}
	if !beforeExists {
		beforeQty = 0
	}
	return afterQty == beforeQty+quantity
}

func (h *Handler) publishItemOperationChatLog(ctx context.Context, req itemGiveRequest, itemName string) (string, string) {
	if h.chatSender == nil {
		return "disabled", ""
	}
	var targetName, sourceName, adventureTitle string
	err := h.db.QueryRowContext(ctx, `
SELECT target.name, COALESCE(source.name,''), COALESCE(a.title,'')
FROM characters target
LEFT JOIN characters source ON source.id=NULLIF($2,'')::uuid
LEFT JOIN adventures a ON a.id=NULLIF($3,'')::uuid
WHERE target.id=$1
`, req.TargetCharacterID, req.SourceCharacterID, req.AdventureID).Scan(&targetName, &sourceName, &adventureTitle)
	if err != nil {
		log.Printf("Foundry item operation chat log skipped: operation=%s stage=resolve_names error=%q", req.OperationID, err)
		return "unknown", ""
	}
	content := fmt.Sprintf("<strong>Передача предмета:</strong> %s × %d. Получатель: %s.",
		html.EscapeString(itemName), req.Quantity, html.EscapeString(targetName))
	if sourceName != "" {
		content += " Источник: " + html.EscapeString(sourceName) + "."
	}
	if adventureTitle != "" {
		content += " Приключение: " + html.EscapeString(adventureTitle) + "."
	} else {
		content += " Без привязки к приключению."
	}
	sendCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	messageID, err := h.chatSender.SendPublicMessage(sendCtx, content)
	if err != nil {
		log.Printf("Foundry item operation chat log outcome unknown: operation=%s error=%q", req.OperationID, err)
		return "unknown", ""
	}
	log.Printf("Foundry item operation chat log sent: operation=%s message=%s", req.OperationID, messageID)
	return "sent", messageID
}

func itemQuantity(snapshot []byte, itemID, itemUUID string) (int, bool, bool) {
	var actor itemSnapshotDocument
	if err := json.Unmarshal(snapshot, &actor); err != nil {
		return 0, false, false
	}
	for _, item := range actor.Items {
		matches := item.ID == itemID || item.Stats.CompendiumSource == itemUUID
		if !matches {
			continue
		}
		raw, ok := item.System["quantity"]
		if !ok {
			return 1, true, false
		}
		var quantity int
		if err := json.Unmarshal(raw, &quantity); err != nil {
			var nested struct {
				Value int `json:"value"`
			}
			if json.Unmarshal(raw, &nested) != nil {
				return 0, true, false
			}
			quantity = nested.Value
		}
		return quantity, true, true
	}
	return 0, false, true
}

func itemQuantityIncreaseVerified(before, after []byte, itemID, itemUUID string, quantity int) bool {
	if quantity < 1 {
		return false
	}
	beforeQty, beforeExists, beforeKnown := itemQuantity(before, itemID, itemUUID)
	afterQty, afterExists, afterKnown := itemQuantity(after, itemID, itemUUID)
	if !afterExists {
		return false
	}
	if !afterKnown {
		return !beforeExists && quantity == 1
	}
	if !beforeKnown {
		return false
	}
	return afterQty == beforeQty+quantity
}

func itemQuantityDecreaseVerified(before, after []byte, itemID, itemUUID string, quantity int) bool {
	if quantity < 1 {
		return false
	}
	beforeQty, beforeExists, beforeKnown := itemQuantity(before, itemID, itemUUID)
	afterQty, _, afterKnown := itemQuantity(after, itemID, itemUUID)
	if !beforeExists || !afterKnown {
		return false
	}
	if !beforeKnown {
		return quantity == 1 && afterQty == 0
	}
	return beforeQty >= quantity && afterQty == beforeQty-quantity
}
