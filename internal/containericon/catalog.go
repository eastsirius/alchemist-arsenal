package containericon

// Def 描述一个可选的货柜类型内置图标。
type Def struct {
	Key      string `json:"key"`
	LabelKey string `json:"label_key"`
}

// DefaultKey 是类型未指定图标时使用的内置图标。
const DefaultKey = "CollectionTag"

var catalog = []Def{
	{Key: "Box", LabelKey: "containerIcon.box"},
	{Key: "TakeawayBox", LabelKey: "containerIcon.takeawayBox"},
	{Key: "Suitcase", LabelKey: "containerIcon.suitcase"},
	{Key: "Briefcase", LabelKey: "containerIcon.briefcase"},
	{Key: "Handbag", LabelKey: "containerIcon.handbag"},
	{Key: "ShoppingBag", LabelKey: "containerIcon.shoppingBag"},
	{Key: "Files", LabelKey: "containerIcon.files"},
	{Key: "Folder", LabelKey: "containerIcon.folder"},
	{Key: "FolderOpened", LabelKey: "containerIcon.folderOpened"},
	{Key: "Document", LabelKey: "containerIcon.document"},
	{Key: "Notebook", LabelKey: "containerIcon.notebook"},
	{Key: "Collection", LabelKey: "containerIcon.collection"},
	{Key: "CollectionTag", LabelKey: "containerIcon.collectionTag"},
	{Key: "Grid", LabelKey: "containerIcon.grid"},
	{Key: "House", LabelKey: "containerIcon.house"},
	{Key: "OfficeBuilding", LabelKey: "containerIcon.officeBuilding"},
	{Key: "Location", LabelKey: "containerIcon.location"},
	{Key: "Key", LabelKey: "containerIcon.key"},
	{Key: "Lock", LabelKey: "containerIcon.lock"},
	{Key: "Tools", LabelKey: "containerIcon.tools"},
	{Key: "Setting", LabelKey: "containerIcon.setting"},
	{Key: "Cpu", LabelKey: "containerIcon.cpu"},
	{Key: "Monitor", LabelKey: "containerIcon.monitor"},
	{Key: "Camera", LabelKey: "containerIcon.camera"},
	{Key: "Star", LabelKey: "containerIcon.star"},
}

// TypeDef 是内置货柜类型的定义。
type TypeDef struct {
	Name        string
	Description string
	IconKey     string
	SortOrder   int
}

var defaultTypes = []TypeDef{
	{Name: "柜子", Description: "带门或抽屉的立式收纳柜", IconKey: "Box", SortOrder: 0},
	{Name: "箱子", Description: "可移动的箱体容器", IconKey: "Suitcase", SortOrder: 1},
	{Name: "抽屉", Description: "柜体内的抽屉单元", IconKey: "TakeawayBox", SortOrder: 2},
	{Name: "架子", Description: "开放式多层置物架", IconKey: "Grid", SortOrder: 3},
	{Name: "收纳盒", Description: "小型收纳盒、整理盒", IconKey: "Collection", SortOrder: 4},
	{Name: "其他", Description: "未归类的容器", IconKey: "CollectionTag", SortOrder: 5},
}

// All 返回内置图标目录的副本。
func All() []Def {
	out := make([]Def, len(catalog))
	copy(out, catalog)
	return out
}

// Valid 判断 key 是否是合法的内置图标。
func Valid(key string) bool {
	for _, def := range catalog {
		if def.Key == key {
			return true
		}
	}
	return false
}

// DefaultTypes 返回内置货柜类型定义的副本。
func DefaultTypes() []TypeDef {
	out := make([]TypeDef, len(defaultTypes))
	copy(out, defaultTypes)
	return out
}
