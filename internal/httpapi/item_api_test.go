package httpapi_test

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
)

type itemClassResp struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	DetailMD        string           `json:"detail_md"`
	UnitPriceCents  int64            `json:"unit_price_cents"`
	Status          string           `json:"status"`
	ItemCount       int64            `json:"item_count"`
	HasPreview      bool             `json:"has_preview"`
	Tags            []tagResp        `json:"tags"`
	AttachmentCount int64            `json:"attachment_count"`
	Attachments     []attachmentResp `json:"attachments"`
}

type tagResp struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	TypeID   int64  `json:"type_id"`
	TypeName string `json:"type_name"`
}

type attachmentResp struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Mime        string `json:"mime"`
	SizeBytes   int64  `json:"size_bytes"`
	RefPath     string `json:"ref_path"`
	Previewable bool   `json:"previewable"`
}

type itemResp struct {
	ID             int64  `json:"id"`
	UID            string `json:"uid"`
	Remark         string `json:"remark"`
	Status         string `json:"status"`
	DisplayStatus  string `json:"display_status"`
	RootStatus     string `json:"root_status"`
	OutboundStatus string `json:"outbound_status"`
	Container      *struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Path string `json:"path"`
	} `json:"container"`
	AttachedTo *struct {
		ID     int64  `json:"id"`
		UID    string `json:"uid"`
		Remark string `json:"remark"`
	} `json:"attached_to"`
	ChildrenCount int64 `json:"children_count"`
	ItemClass     struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"item_class"`
}

type pageResp[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type itemLogEntry struct {
	Action string `json:"action"`
	Remark string `json:"remark"`
	Actor  struct {
		ID          int64  `json:"id"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	} `json:"actor"`
	Changes []struct {
		Field string `json:"field"`
		Old   any    `json:"old"`
		New   any    `json:"new"`
	} `json:"changes"`
}

type itemWithClassResp struct {
	Class itemClassResp `json:"class"`
	Items []itemResp    `json:"items"`
}

func createItemTestContainer(t *testing.T, client *http.Client, serverURL string, wsID int64, name string) int64 {
	t.Helper()
	types := listContainerTypes(t, client, serverURL, wsID)
	cabinet := findContainerType(t, types, "柜子")
	status, raw := doing(t, client, serverURL, "POST",
		fmt.Sprintf("/api/v1/workspaces/%d/containers", wsID),
		map[string]any{"name": name, "container_type_id": cabinet.ID})
	if status != http.StatusCreated {
		t.Fatalf("create container status=%d body=%s", status, raw)
	}
	return decode[containerNode](t, raw).ID
}

func createItemTestClass(t *testing.T, client *http.Client, serverURL string, wsID int64, payload map[string]any) itemClassResp {
	t.Helper()
	status, raw := doing(t, client, serverURL, "POST",
		fmt.Sprintf("/api/v1/workspaces/%d/item-classes", wsID), payload)
	if status != http.StatusCreated {
		t.Fatalf("create item class status=%d body=%s", status, raw)
	}
	return decode[itemClassResp](t, raw)
}

func createItemTestItems(t *testing.T, client *http.Client, serverURL string, wsID, classID, containerID int64, quantity int, remark string) []itemResp {
	t.Helper()
	status, raw := doing(t, client, serverURL, "POST",
		fmt.Sprintf("/api/v1/workspaces/%d/items", wsID),
		map[string]any{
			"item_class_id": classID,
			"container_id":  containerID,
			"quantity":      quantity,
			"remark":        remark,
		})
	if status != http.StatusCreated {
		t.Fatalf("create items status=%d body=%s", status, raw)
	}
	return decode[[]itemResp](t, raw)
}

func uploadItemAttachment(t *testing.T, client *http.Client, serverURL string, wsID, classID int64, name, filename, contentType string, data []byte) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if name != "" {
		_ = writer.WriteField("name", name)
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req, err := http.NewRequest("POST",
		fmt.Sprintf("%s/api/v1/workspaces/%d/item-classes/%d/attachments", serverURL, wsID, classID), &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload attachment: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func uploadItemPreview(t *testing.T, client *http.Client, serverURL string, wsID, classID int64, filename string, data []byte) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", "image/png")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req, err := http.NewRequest("POST",
		fmt.Sprintf("%s/api/v1/workspaces/%d/item-classes/%d/preview", serverURL, wsID, classID), &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload preview: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestItemClassAndItems(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	containerID := createItemTestContainer(t, admin, srv.URL, wsID, "工具柜")

	// 标签用于物品类
	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具标签"})
	if status != http.StatusCreated {
		t.Fatalf("create label type status=%d body=%s", status, raw)
	}
	labelType := decode[labelTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", labelType.ID), map[string]any{"name": "常用"})
	if status != http.StatusCreated {
		t.Fatalf("create label status=%d body=%s", status, raw)
	}
	label := decode[labelNode](t, raw)

	class := createItemTestClass(t, admin, srv.URL, wsID, map[string]any{
		"name": "M3 螺丝", "description": "不锈钢", "detail_md": "# M3 螺丝",
		"unit_price_cents": 199, "status": "normal", "tag_ids": []int64{label.ID},
	})
	if class.ItemCount != 0 || len(class.Tags) != 1 || class.Tags[0].Name != "常用" {
		t.Fatalf("物品类初始状态异常: %+v", class)
	}
	if class.DetailMD != "# M3 螺丝" {
		t.Fatalf("详情未返回: %q", class.DetailMD)
	}

	status, raw = do(t, admin, "GET", srv.URL+base+"/item-classes", nil, nil)
	page := decode[pageResp[itemClassResp]](t, raw)
	if status != http.StatusOK || page.Total != 1 || page.Items[0].ItemCount != 0 {
		t.Fatalf("物品类列表异常: %d %s", status, raw)
	}

	items := createItemTestItems(t, admin, srv.URL, wsID, class.ID, containerID, 2, "批次一")
	if len(items) != 2 {
		t.Fatalf("应创建 2 个物品, got %d", len(items))
	}
	if len(items[0].UID) != 32 || items[0].DisplayStatus != "normal" || items[0].OutboundStatus != "in_stock" {
		t.Fatalf("物品初始状态异常: %+v", items[0])
	}
	if items[0].Container == nil || items[0].Container.Path != "工具柜" {
		t.Fatalf("容器路径异常: %+v", items[0].Container)
	}

	status, raw = do(t, admin, "GET", srv.URL+base+"/item-classes", nil, nil)
	page = decode[pageResp[itemClassResp]](t, raw)
	if page.Items[0].ItemCount != 2 {
		t.Fatalf("物品类计数应为 2, got %d", page.Items[0].ItemCount)
	}

	// 重名
	status, raw = doing(t, admin, srv.URL, "POST", base+"/item-classes", map[string]any{"name": "M3 螺丝"})
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "ITEM_CLASS_NAME_EXISTS" {
		t.Fatalf("重名物品类期望 409, got %d %s", status, raw)
	}

	// 废弃一个物品并带备注
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/deprecate", items[0].ID), map[string]any{"remark": "损坏"})
	if status != http.StatusOK {
		t.Fatalf("deprecate item status=%d body=%s", status, raw)
	}
	deprecated := decode[itemResp](t, raw)
	if deprecated.DisplayStatus != "deprecated" {
		t.Fatalf("废弃后状态异常: %s", raw)
	}

	status, raw = do(t, admin, "GET", srv.URL+base+"/items", nil, nil)
	pageItems := decode[pageResp[itemResp]](t, raw)
	if pageItems.Total != 1 {
		t.Fatalf("默认应隐藏废弃物品, total=%d", pageItems.Total)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+"/items?show_deprecated=true", nil, nil)
	pageItems = decode[pageResp[itemResp]](t, raw)
	if pageItems.Total != 2 {
		t.Fatalf("勾选后应显示废弃物品, total=%d", pageItems.Total)
	}

	// 废弃物品类，已有物品仍可出库
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/item-classes/%d/deprecate", class.ID), map[string]any{"remark": "停产"})
	if status != http.StatusOK {
		t.Fatalf("deprecate class status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/stock-out", items[1].ID), map[string]any{"remark": "借给张三"})
	if status != http.StatusOK {
		t.Fatalf("废弃类下物品应可出库: %d %s", status, raw)
	}
	stockedOut := decode[itemResp](t, raw)
	if stockedOut.OutboundStatus != "out_stock" {
		t.Fatalf("出库状态异常: %+v", stockedOut)
	}

	// 废弃类下不能新增物品
	status, raw = doing(t, admin, srv.URL, "POST", base+"/items", map[string]any{
		"item_class_id": class.ID, "container_id": containerID, "quantity": 1,
	})
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "ITEM_CLASS_DEPRECATED" {
		t.Fatalf("废弃类下新增物品期望 409, got %d %s", status, raw)
	}

	// 修改物品类并检查日志
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/item-classes/%d/restore", class.ID), nil)
	if status != http.StatusOK {
		t.Fatalf("restore class status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/item-classes/%d", class.ID), map[string]any{
		"description": "升级为 304", "unit_price_cents": 299,
	})
	if status != http.StatusOK {
		t.Fatalf("update class status=%d body=%s", status, raw)
	}

	// 物品类日志
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/item-classes/%d/logs", class.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("class logs status=%d body=%s", status, raw)
	}
	logs := decode[pageResp[itemLogEntry]](t, raw)
	if logs.Total < 3 {
		t.Fatalf("物品类日志数量异常: %d %s", logs.Total, raw)
	}
	foundUpdate := false
	for _, entry := range logs.Items {
		if entry.Action == "update" {
			foundUpdate = true
			if !strings.Contains(fmt.Sprint(entry.Changes), "unit_price_cents") {
				t.Fatalf("更新日志缺少价格变更: %+v", entry.Changes)
			}
		}
	}
	if !foundUpdate {
		t.Fatal("缺少更新日志")
	}

	// 物品日志：出库备注与废弃备注
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/items/%d/logs", items[1].ID), nil, nil)
	itemLogs := decode[pageResp[itemLogEntry]](t, raw)
	if status != http.StatusOK || itemLogs.Total < 2 {
		t.Fatalf("物品日志异常: %d %s", status, raw)
	}
	foundOut := false
	for _, entry := range itemLogs.Items {
		if entry.Action == "stock_out" && entry.Remark == "借给张三" {
			foundOut = true
		}
	}
	if !foundOut {
		t.Fatalf("出库日志或备注缺失: %s", raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/items/%d/logs", items[0].ID), nil, nil)
	deprecatedLogs := decode[pageResp[itemLogEntry]](t, raw)
	foundDeprecate := false
	for _, entry := range deprecatedLogs.Items {
		if entry.Action == "deprecate" && entry.Remark == "损坏" {
			foundDeprecate = true
		}
	}
	if !foundDeprecate {
		t.Fatalf("废弃日志或备注缺失: %s", raw)
	}
}

func TestItemWithClass(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	containerID := createItemTestContainer(t, admin, srv.URL, wsID, "工具柜")

	status, raw := doing(t, admin, srv.URL, "POST", base+"/items/with-class", map[string]any{
		"class": map[string]any{
			"name": "M4 螺丝", "description": "新品类", "detail_md": "## 说明",
			"unit_price_cents": 250, "status": "normal",
		},
		"container_id": containerID,
		"quantity":     3,
		"remark":       "首批",
	})
	if status != http.StatusCreated {
		t.Fatalf("create with class status=%d body=%s", status, raw)
	}
	result := decode[itemWithClassResp](t, raw)
	if result.Class.Name != "M4 螺丝" || result.Class.ItemCount != 3 || len(result.Items) != 3 {
		t.Fatalf("同时创建结果异常: %s", raw)
	}
	for _, item := range result.Items {
		if item.ItemClass.ID != result.Class.ID || len(item.UID) != 32 {
			t.Fatalf("物品数据异常: %+v", item)
		}
	}
}

func TestItemAttach(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	containerID := createItemTestContainer(t, admin, srv.URL, wsID, "设备柜")
	class := createItemTestClass(t, admin, srv.URL, wsID, map[string]any{
		"name": "模块", "unit_price_cents": 100,
	})
	items := createItemTestItems(t, admin, srv.URL, wsID, class.ID, containerID, 3, "")
	a, b, c := items[0], items[1], items[2]
	_ = c

	// A 附属到 B
	status, raw := doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/attach", a.ID), map[string]any{"target_item_id": b.ID})
	if status != http.StatusOK {
		t.Fatalf("attach status=%d body=%s", status, raw)
	}
	attached := decode[itemResp](t, raw)
	if attached.DisplayStatus != "attached" || attached.AttachedTo == nil || attached.AttachedTo.ID != b.ID {
		t.Fatalf("附属结果异常: %s", raw)
	}

	// B 出库，A 继承出库状态
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/stock-out", b.ID), map[string]any{"remark": "现场"})
	if status != http.StatusOK {
		t.Fatalf("stock out B status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/items/%d", a.ID), nil, nil)
	inherited := decode[itemResp](t, raw)
	if inherited.OutboundStatus != "out_stock" || inherited.RootStatus != "normal" {
		t.Fatalf("继承状态异常: %s", raw)
	}

	// 成环
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/attach", b.ID), map[string]any{"target_item_id": a.ID})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "ITEM_CYCLE" {
		t.Fatalf("成环附属期望 400, got %d %s", status, raw)
	}

	// 附属物品不能废弃/出库
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/deprecate", a.ID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "ITEM_ATTACHED" {
		t.Fatalf("附属物品废弃期望 409, got %d %s", status, raw)
	}
	status, _ = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/stock-out", a.ID), nil)
	if status != http.StatusConflict {
		t.Fatalf("附属物品出库期望 409, got %d", status)
	}

	// 取消附属并重设属性
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/detach", a.ID), map[string]any{
			"status": "normal", "container_id": containerID, "outbound_status": "in_stock",
		})
	if status != http.StatusOK {
		t.Fatalf("detach status=%d body=%s", status, raw)
	}
	detached := decode[itemResp](t, raw)
	if detached.DisplayStatus != "normal" || detached.AttachedTo != nil || detached.OutboundStatus != "in_stock" {
		t.Fatalf("取消附属结果异常: %s", raw)
	}

	// 有附属子物品时父物品不可废弃
	status, _ = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/attach", a.ID), map[string]any{"target_item_id": b.ID})
	if status != http.StatusOK {
		t.Fatalf("re-attach status=%d", status)
	}
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/items/%d/deprecate", b.ID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "ITEM_HAS_CHILDREN" {
		t.Fatalf("父物品废弃期望 409, got %d %s", status, raw)
	}

	// 日志包含附属与取消附属
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/items/%d/logs", a.ID), nil, nil)
	logs := decode[pageResp[itemLogEntry]](t, raw)
	if status != http.StatusOK {
		t.Fatalf("item logs status=%d body=%s", status, raw)
	}
	foundAttach, foundDetach := false, false
	for _, entry := range logs.Items {
		if entry.Action == "attach" {
			foundAttach = true
		}
		if entry.Action == "detach" {
			foundDetach = true
		}
	}
	if !foundAttach || !foundDetach {
		t.Fatalf("附属日志缺失: %s", raw)
	}
}

func TestItemPermissionsAndContainerDeletion(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	containerID := createItemTestContainer(t, admin, srv.URL, wsID, "工具柜")
	class := createItemTestClass(t, admin, srv.URL, wsID, map[string]any{"name": "螺丝"})
	items := createItemTestItems(t, admin, srv.URL, wsID, class.ID, containerID, 1, "")
	itemID := items[0].ID

	status, raw := doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "alice", "display_name": "爱丽丝", "password": "alice12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create alice status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/members", map[string]any{"username": "alice", "role": "member"})
	if status != http.StatusNoContent {
		t.Fatalf("invite alice status=%d body=%s", status, raw)
	}
	alice := newClient(t)
	status, raw = do(t, alice, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "alice", "password": "alice12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("alice login status=%d body=%s", status, raw)
	}
	do(t, alice, "GET", srv.URL+"/api/v1/me", nil, nil)

	status, _ = do(t, alice, "GET", srv.URL+base+"/items", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("成员读取物品期望 200, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "POST", base+"/item-classes", map[string]any{"name": "越权"})
	if status != http.StatusForbidden {
		t.Fatalf("成员创建物品类期望 403, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "POST", base+"/items", map[string]any{
		"item_class_id": class.ID, "container_id": containerID, "quantity": 1,
	})
	if status != http.StatusForbidden {
		t.Fatalf("成员创建物品期望 403, got %d", status)
	}

	// 跨工作空间
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "隔离库"})
	other := decode[workspaceItem](t, raw)
	status, _ = do(t, admin, "GET",
		srv.URL+fmt.Sprintf("/api/v1/workspaces/%d/items/%d", other.ID, itemID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("跨工作空间访问物品期望 404, got %d", status)
	}

	// 容器内有物品时不可删除
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/containers/%d", containerID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "CONTAINER_IN_USE" {
		t.Fatalf("删除有物品容器期望 409, got %d %s", status, raw)
	}
}

func TestItemClassTagsCleanupOnLabelDelete(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具"})
	labelType := decode[labelTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/label-types/%d/labels", labelType.ID), map[string]any{"name": "常用"})
	label := decode[labelNode](t, raw)
	class := createItemTestClass(t, admin, srv.URL, wsID, map[string]any{
		"name": "带标签类", "tag_ids": []int64{label.ID},
	})

	status, raw = doing(t, admin, srv.URL, "DELETE",
		base+fmt.Sprintf("/label-types/%d", labelType.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete label type status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/item-classes/%d", class.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("class detail status=%d body=%s", status, raw)
	}
	detail := decode[itemClassResp](t, raw)
	if len(detail.Tags) != 0 {
		t.Fatalf("标签删除后物品类标签应清空: %s", raw)
	}
}

func TestItemAttachmentsAndPreview(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	class := createItemTestClass(t, admin, srv.URL, wsID, map[string]any{"name": "带附件类"})

	// 上传内建附件
	content := []byte("# 使用说明\n")
	status, raw := uploadItemAttachment(t, admin, srv.URL, wsID, class.ID, "说明书", "readme.md", "text/markdown", content)
	if status != http.StatusCreated {
		t.Fatalf("upload attachment status=%d body=%s", status, raw)
	}
	attachment := decode[attachmentResp](t, raw)
	if attachment.Kind != "builtin" || !attachment.Previewable || attachment.Name != "说明书" {
		t.Fatalf("附件数据异常: %+v", attachment)
	}

	status, raw = do(t, admin, "GET",
		srv.URL+base+fmt.Sprintf("/item-classes/%d/attachments", class.ID), nil, nil)
	list := decode[[]attachmentResp](t, raw)
	if status != http.StatusOK || len(list) != 1 {
		t.Fatalf("附件列表异常: %d %s", status, raw)
	}

	status, raw = do(t, admin, "GET",
		srv.URL+base+fmt.Sprintf("/item-classes/%d/attachments/%d/content", class.ID, attachment.ID), nil, nil)
	if status != http.StatusOK || !bytes.Equal(raw, content) {
		t.Fatalf("附件内容异常: %d %q", status, raw)
	}

	// 引用附件
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/item-classes/%d/attachments/reference", class.ID),
		map[string]any{"name": "外部资料", "ref_path": "https://example.com/doc.pdf"})
	if status != http.StatusCreated {
		t.Fatalf("add reference status=%d body=%s", status, raw)
	}
	ref := decode[attachmentResp](t, raw)
	if ref.Kind != "reference" || ref.RefPath == "" {
		t.Fatalf("引用附件异常: %+v", ref)
	}

	// 预览图
	img := pngBytes(t)
	status, raw = uploadItemPreview(t, admin, srv.URL, wsID, class.ID, "preview.png", img)
	if status != http.StatusNoContent {
		t.Fatalf("upload preview status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/item-classes/%d/preview", class.ID), nil, nil)
	if status != http.StatusOK || !bytes.Equal(raw, img) {
		t.Fatalf("预览图读取异常: %d size=%d", status, len(raw))
	}

	// SVG 预览拒绝
	status, raw = uploadItemPreview(t, admin, srv.URL, wsID, class.ID, "x.svg",
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "ITEM_PREVIEW_INVALID" {
		t.Fatalf("SVG 预览期望 400, got %d %s", status, raw)
	}

	// 删除预览图
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/item-classes/%d/preview", class.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete preview status=%d body=%s", status, raw)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/item-classes/%d/preview", class.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("删除后预览图期望 404, got %d", status)
	}

	// 删除附件
	status, raw = doing(t, admin, srv.URL, "DELETE",
		base+fmt.Sprintf("/item-classes/%d/attachments/%d", class.ID, attachment.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete attachment status=%d body=%s", status, raw)
	}

	// 废弃后禁止上传
	status, _ = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/item-classes/%d/deprecate", class.ID), map[string]any{"remark": "停用"})
	if status != http.StatusOK {
		t.Fatalf("deprecate class status=%d", status)
	}
	status, raw = uploadItemAttachment(t, admin, srv.URL, wsID, class.ID, "", "x.txt", "text/plain", []byte("x"))
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "ITEM_CLASS_DEPRECATED" {
		t.Fatalf("废弃类上传附件期望 409, got %d %s", status, raw)
	}
}
