package weather

// 中国主要城市代码映射表 (QWeather Location ID)
// 来源: https://dev.qweather.com/docs/api/geo/city-lookup/
var CityCodeMap = map[string]string{
	// 华北
	"北京":    "101010100",
	"天津":    "101030100",
	"石家庄":  "101090101",
	"太原":    "101100101",
	"呼和浩特": "101080101",

	// 东北
	"沈阳":    "101070101",
	"长春":    "101060101",
	"哈尔滨":  "101050101",
	"大连":    "101070201",
	"吉林":    "101060201",
	"鞍山":    "101070301",
	"抚顺":    "101070401",
	"齐齐哈尔": "101050201",

	// 华东
	"上海":    "101020100",
	"南京":    "101190101",
	"杭州":    "101210101",
	"合肥":    "101220101",
	"福州":    "101230101",
	"厦门":    "101230201",
	"南昌":    "101240101",
	"济南":    "101120101",
	"青岛":    "101120201",
	"烟台":    "101120501",
	"威海":    "101120301",
	"潍坊":    "101120601",
	"淄博":    "101120401",
	"苏州":    "101190401",
	"无锡":    "101190201",
	"常州":    "101191101",
	"徐州":    "101190801",
	"南通":    "101190701",
	"扬州":    "101190601",
	"宁波":    "101210401",
	"温州":    "101210601",
	"嘉兴":    "101210301",
	"绍兴":    "101210501",
	"金华":    "101210901",
	"台州":    "101211001",
	"泉州":    "101230501",
	"漳州":    "101230601",
	"九江":    "101240201",
	"赣州":    "101240701",
	"景德镇":  "101240801",

	// 华中
	"武汉":    "101200101",
	"长沙":    "101250101",
	"郑州":    "101180101",
	"洛阳":    "101180901",
	"开封":    "101180801",
	"南宁":    "101300101",
	"桂林":    "101300501",
	"柳州":    "101300301",
	"海口":    "101310101",
	"三亚":    "101310201",

	// 华南
	"广州":    "101280101",
	"深圳":    "101280601",
	"珠海":    "101280701",
	"东莞":    "101280901",
	"佛山":    "101280800",
	"中山":    "101281001",
	"惠州":    "101281001",
	"汕头":    "101281001",
	"湛江":    "101281601",
	"江门":    "101281401",
	"肇庆":    "101280301",
	"韶关":    "101280201",

	// 西南
	"成都":    "101270101",
	"重庆":    "101040100",
	"昆明":    "101290101",
	"贵阳":    "101260101",
	"拉萨":    "101140101",
	"西安":    "101110101",
	"咸阳":    "101110200",
	"兰州":    "101130101",
	"西宁":    "101150101",
	"银川":    "101170101",
	"乌鲁木齐": "101130101",
	"绵阳":    "101270401",
	"德阳":    "101272001",
	"南充":    "101270501",
	"宜宾":    "101270901",
	"泸州":    "101271001",
	"攀枝花":  "101271201",
	"乐山":    "101271401",
	"大理":    "101290201",
	"丽江":    "101291401",

	// 港澳台
	"香港":    "101320101",
	"澳门":    "101330101",
	"台北":    "101340101",
	"高雄":    "101340201",
	"基隆":    "101340301",
}

// CityInfo 城市信息
type CityInfo struct {
	Name     string `json:"name"`     // 城市名
	Code     string `json:"code"`     // 城市代码
	Province string `json:"province"` // 所属省份
}

// GetCityCode 根据城市名获取代码
func GetCityCode(cityName string) string {
	if code, ok := CityCodeMap[cityName]; ok {
		return code
	}
	return ""
}

// SearchCities 搜索城市（支持模糊匹配）
func SearchCities(keyword string) []CityInfo {
	var results []CityInfo
	for name, code := range CityCodeMap {
		if containsIgnoreCase(name, keyword) {
			results = append(results, CityInfo{
				Name: name,
				Code: code,
			})
		}
	}
	return results
}

// containsIgnoreCase 忽略大小写的包含判断
func containsIgnoreCase(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return contains(s, substr)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}
