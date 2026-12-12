package labelicon

// Def 描述一个内置标签图标。Key 是稳定标识，LabelKey 是前端 i18n 文案键。
type Def struct {
	Key      string `json:"key"`
	LabelKey string `json:"label_key"`
}

// DefaultKey 是标签未指定图标时使用的内置图标。
const DefaultKey = "CollectionTag"

var catalog = []Def{
	{Key: "Box", LabelKey: "labelIcon.box"},
	{Key: "Collection", LabelKey: "labelIcon.collection"},
	{Key: "CollectionTag", LabelKey: "labelIcon.collectionTag"},
	{Key: "PriceTag", LabelKey: "labelIcon.priceTag"},
	{Key: "Folder", LabelKey: "labelIcon.folder"},
	{Key: "FolderOpened", LabelKey: "labelIcon.folderOpened"},
	{Key: "Files", LabelKey: "labelIcon.files"},
	{Key: "Document", LabelKey: "labelIcon.document"},
	{Key: "Notebook", LabelKey: "labelIcon.notebook"},
	{Key: "Location", LabelKey: "labelIcon.location"},
	{Key: "House", LabelKey: "labelIcon.house"},
	{Key: "OfficeBuilding", LabelKey: "labelIcon.officeBuilding"},
	{Key: "Briefcase", LabelKey: "labelIcon.briefcase"},
	{Key: "Suitcase", LabelKey: "labelIcon.suitcase"},
	{Key: "ShoppingBag", LabelKey: "labelIcon.shoppingBag"},
	{Key: "Key", LabelKey: "labelIcon.key"},
	{Key: "Lock", LabelKey: "labelIcon.lock"},
	{Key: "Tools", LabelKey: "labelIcon.tools"},
	{Key: "Setting", LabelKey: "labelIcon.setting"},
	{Key: "Cpu", LabelKey: "labelIcon.cpu"},
	{Key: "Monitor", LabelKey: "labelIcon.monitor"},
	{Key: "Camera", LabelKey: "labelIcon.camera"},
	{Key: "Headset", LabelKey: "labelIcon.headset"},
	{Key: "Watch", LabelKey: "labelIcon.watch"},
	{Key: "Star", LabelKey: "labelIcon.star"},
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
