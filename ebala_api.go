package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

const ebalaAPIVersion = 1

type apiRequest struct {
	APIVersion int             `json:"api_version"`
	Operation  string          `json:"operation"`
	Input      json.RawMessage `json:"input,omitempty"`
	Report     *apiReport      `json:"report,omitempty"`
}
type apiReport struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
}
type apiResponse struct {
	APIVersion int    `json:"api_version"`
	Ebala      string `json:"ebala_version"`
	OK         bool   `json:"ok"`
	Operation  string `json:"operation,omitempty"`
	Result     any    `json:"result,omitempty"`
	Report     string `json:"report,omitempty"`
	Error      string `json:"error,omitempty"`
}
type apiPlacementInput struct {
	SpansMM []float64    `json:"spans_mm"`
	Trains  []CraneTrain `json:"trains"`
}
type apiCatalogInput struct {
	Catalog string `json:"catalog"`
	Query   string `json:"query,omitempty"`
	ID      string `json:"id,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}
type apiSP20Input struct {
	ID     string  `json:"id"`
	Mode   int     `json:"mode"`
	Area   float64 `json:"area_m2,omitempty"`
	Floors int     `json:"floors,omitempty"`
}
type apiProjectInput struct {
	Path string `json:"path"`
}
type apiLookupInput struct {
	Query string `json:"query"`
}
type apiSnowInterval struct {
	X1       float64  `json:"x1_m"`
	X2       float64  `json:"x2_m"`
	Mu1      float64  `json:"mu1"`
	Mu2      float64  `json:"mu2"`
	Norm1    float64  `json:"norm1_kpa"`
	Norm2    float64  `json:"norm2_kpa"`
	Design1  float64  `json:"design1_kpa"`
	Design2  float64  `json:"design2_kpa"`
	Reduced1 *float64 `json:"reduced1_kpa,omitempty"`
	Reduced2 *float64 `json:"reduced2_kpa,omitempty"`
}

func apiDecode(data []byte, dst any) error {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if len(bytes.TrimSpace(data)) == 0 || bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("Требуется объект JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var rest any
	if err := dec.Decode(&rest); err != io.EOF {
		return fmt.Errorf("После объекта JSON обнаружены лишние данные")
	}
	return nil
}
func apiSchema(t reflect.Type, active map[reflect.Type]bool) any {
	switch t.Kind() {
	case reflect.Pointer:
		return apiSchema(t.Elem(), active)
	case reflect.Slice, reflect.Array:
		return map[string]any{"array_of": apiSchema(t.Elem(), active)}
	case reflect.Map:
		return "object (map)"
	case reflect.Struct:
		if active[t] {
			return t.Name()
		}
		active[t] = true
		defer delete(active, t)
		fields := map[string]any{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" {
				continue
			}
			n := strings.Split(f.Tag.Get("json"), ",")[0]
			if n == "-" {
				continue
			}
			if n == "" {
				n = f.Name
			}
			fields[n] = apiSchema(f.Type, active)
		}
		return fields
	default:
		return t.Kind().String()
	}
}
func apiDescribe() any {
	models := map[string]any{
		"snow": SnowCalc{}, "wind": WindInput{}, "ice": IceLoadCalc{}, "weight": WeightCalc{},
		"crane_placement": apiPlacementInput{}, "site": Site{}, "catalog": apiCatalogInput{},
		"sp20": apiSP20Input{}, "temporary": TempSelection{}, "project_read": apiProjectInput{},
		"project_report": apiProjectInput{}, "climate_lookup": apiLookupInput{}, "seismic_lookup": apiLookupInput{},
	}
	schemas := map[string]any{}
	for name, v := range models {
		schemas[name] = apiSchema(reflect.TypeOf(v), map[reflect.Type]bool{})
	}
	return map[string]any{"operations": schemas, "report_modes": []string{"brief", "full"},
		"snow_shapes":   []string{"flat", "mono", "gable", "vault", "skylight", "shed", "multi_gable", "multi_vault", "cone", "dome", "parapet"},
		"documentation": "API.md", "units": "JSON uses decimal point; lengths and loads use units in field names or API.md. Engineer supplies zoning and actual geometry."}
}
func apiReportMode(r *apiReport) (wordReportMode, error) {
	if r == nil {
		return wordReportFull, nil
	}
	if !filepath.IsAbs(r.Path) || !strings.EqualFold(filepath.Ext(r.Path), ".docx") {
		return 0, fmt.Errorf("report.path: абсолютный путь .docx")
	}
	if _, err := os.Stat(r.Path); err == nil {
		return 0, fmt.Errorf("Файл отчёта уже существует: %s", r.Path)
	} else if !os.IsNotExist(err) {
		return 0, err
	}
	switch r.Mode {
	case "brief":
		return wordReportBrief, nil
	case "full":
		return wordReportFull, nil
	default:
		return 0, fmt.Errorf("report.mode: brief или full")
	}
}
func apiSnowIntervals(s SnowCalc, intervals []SnowInterval) []apiSnowInterval {
	out := make([]apiSnowInterval, 0, len(intervals))
	for _, p := range intervals {
		m1, m2 := p.Mu, p.endMu()
		r := apiSnowInterval{X1: p.X1, X2: p.X2, Mu1: m1, Mu2: m2, Norm1: s.Q(m1), Norm2: s.Q(m2), Design1: s.QDesign(m1), Design2: s.QDesign(m2)}
		if s.ReducedApplicable() {
			a, b := s.QReduced(m1), s.QReduced(m2)
			r.Reduced1 = &a
			r.Reduced2 = &b
		}
		out = append(out, r)
	}
	return out
}
func apiSnowResult(s SnowCalc) any {
	cases := make([]any, 0, len(s.Cases))
	if !snowSpecialShape(s.Shape) {
		for i, c := range s.Cases {
			local := snowCaseCalc(s, c)
			entry := map[string]any{"case_index": i, "title": c.Title, "source": c.Source, "note": c.Note, "roof_group": c.RoofGroup, "lantern_group": c.LanternGroup, "lantern_zone": c.LanternZone, "ce": local.CE, "ct": local.CT, "gamma": local.Gamma, "ground_kpa": local.Ground, "norm_kpa_per_mu": local.Q(1), "design_kpa_per_mu": local.QDesign(1), "intervals": apiSnowIntervals(local, c.Intervals), "cross_intervals": apiSnowIntervals(local, c.Cross)}
			if len(c.PlanRegions) > 0 {
				entry["intervals"] = []apiSnowInterval{}
				entry["plan_regions"] = apiSnowPlanRegions(local, c.PlanRegions)
				entry["intervals_role"] = "plan_regions_only"
			}
			cases = append(cases, entry)
		}
	}
	warnings := []string{}
	for _, w := range []string{snowLargeRoofWarning(s), snowParapetWarning(s), snowHighRoofWarning(s), snowPairWarning(s), snowRidgeNotice(s), snowLongitudinalNotice(s)} {
		if w != "" {
			warnings = append(warnings, w)
		}
	}
	out := map[string]any{"calculation": s, "loads": cases, "warnings": warnings, "formula_lines": s.FormulaLines(), "note": "Независимые варианты не суммировать. Зоны одного lantern_group действуют совместно. Для полярных точек умножать mu на norm_kpa_per_mu и design_kpa_per_mu своего case_index. Для специальных схем см. calculation.b14_result или slide_result."}
	if c := snowAPICombined(s); c != nil {
		out["combined_loads"] = c
		out["combined_loads_note"] = "Готовые сочетания: части одного combination_index действуют совместно. x в общей системе, y от собственного торца кровли; зоны A/B/C одной кровли одновременны. При неизвестном смещении торцов фактические границы зон задаются инженером."
	}
	return out
}
func apiCatalog(in apiCatalogInput) (any, error) {
	if in.Limit == 0 {
		in.Limit = 50
	}
	if in.Limit < 1 || in.Limit > 500 {
		return nil, fmt.Errorf("limit: 1..500")
	}
	q := strings.ToLower(strings.TrimSpace(in.Query))
	matches := func(id, title string) bool {
		return (in.ID == "" || id == in.ID) && (q == "" || strings.Contains(strings.ToLower(id+" "+title), q))
	}
	rows := []any{}
	switch in.Catalog {
	case "sp20":
		g, e := loadSP20Guide(filepath.Join(storageRoot(), "Catalog", "sp20_guide.json"))
		if e != nil {
			return nil, e
		}
		for _, v := range g.Records {
			if matches(v.ID, v.Title+" "+v.Category) {
				rows = append(rows, v)
			}
		}
	case "temporary":
		g, e := loadTempCatalog(filepath.Join(storageRoot(), "Catalog", "temporary_loads.json"))
		if e != nil {
			return nil, e
		}
		for _, v := range g.Records {
			if matches(v.ID, v.Title+" "+v.Group) {
				rows = append(rows, v)
			}
		}
	case "cranes":
		// Return the installed catalogue unchanged, without guessing its schema.
		b, e := os.ReadFile(filepath.Join(storageRoot(), "Catalog", "cranes_gost_handbook.json"))
		if e != nil {
			return nil, e
		}
		if in.ID != "" || q != "" {
			return nil, fmt.Errorf("Для cranes получить весь справочник без фильтра и выбрать запись по его полям")
		}
		if !json.Valid(b) {
			return nil, fmt.Errorf("Некорректный JSON справочника")
		}
		return json.RawMessage(b), nil
	default:
		return nil, fmt.Errorf("catalog: sp20, temporary или cranes")
	}
	total := len(rows)
	if total > in.Limit {
		rows = rows[:in.Limit]
	}
	return map[string]any{"total": total, "records": rows, "truncated": len(rows) < total}, nil
}
func apiCalculate(req apiRequest) (any, func(string, wordReportMode) error, error) {
	switch req.Operation {
	case "describe":
		return apiDescribe(), nil, nil
	case "snow":
		var s SnowCalc
		if e := apiDecode(req.Input, &s); e != nil {
			return nil, nil, e
		}
		if s.RoofAssembly != nil || s.Shape == "assembly" {
			return nil, nil, fmt.Errorf("Экспериментальный конструктор отложен")
		}
		if s.LeftTransport != nil || s.UpperRoof.Transport != nil || s.LowerRoof.Transport != nil || s.RightRoof != nil && s.RightRoof.Transport != nil || s.LowerCanopy {
			return nil, nil, fmt.Errorf("Расширенный снегоперенос отложен; используйте геометрию кровель")
		}
		if s.Region == "" || s.Ground <= 0 || s.Terrain == "" || s.Gamma != 1.4 || s.Shape == "" {
			return nil, nil, fmt.Errorf("Укажите shape, region, ground_kpa, terrain, gamma и геометрию")
		}
		s.Cases = nil
		s.Enabled = true
		out, e := SnowCompute(s)
		if e != nil {
			return nil, nil, e
		}
		return apiSnowResult(out), func(p string, m wordReportMode) error { return ExportSnowWordMode(out, p, m) }, nil
	case "wind":
		var in WindInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		if in.Region == "" && !in.ManualW0 || in.Terrain == "" || in.Geometry == "" || in.Gamma <= 0 || in.PulseMode == "" {
			return nil, nil, fmt.Errorf("Укажите район (или ручное w0), terrain, geometry, gamma_f, pulse_mode")
		}
		if in.PulseMode != "mean" && in.PulseMode != "nonresonant" {
			return nil, nil, fmt.Errorf("pulse_mode: mean или nonresonant; резонансный расчёт не реализован")
		}
		out, e := CalculateWindVariants(in)
		if e != nil {
			return nil, nil, e
		}
		r := TempReport{Version: 1, Winds: []WindCalculation{out}}
		return out, func(p string, m wordReportMode) error { return exportTempWordMode(r, p, m) }, nil
	case "ice":
		var s IceLoadCalc
		if e := apiDecode(req.Input, &s); e != nil {
			return nil, nil, e
		}
		if s.Region == "" || s.Shape == "" || s.BaseMM <= 0 {
			return nil, nil, fmt.Errorf("Укажите region, shape, base_thickness_mm")
		}
		s.Enabled = true
		s.Points = nil
		out, e := IceCompute(s)
		if e != nil {
			return nil, nil, e
		}
		return out, func(p string, m wordReportMode) error { return ExportIceWordMode(out, p, m) }, nil
	case "weight":
		var w WeightCalc
		if e := apiDecode(req.Input, &w); e != nil {
			return nil, nil, e
		}
		if len(w.Rows) == 0 {
			return nil, nil, fmt.Errorf("Нет строк собственного веса")
		}
		if e := w.Validate(); e != nil {
			return nil, nil, e
		}
		a, b, g := w.Totals()
		rows := []any{}
		for _, r := range w.Rows {
			n := r.NormKgf()
			rows = append(rows, map[string]any{"name": r.Name, "norm_kgf_m2": n, "design_kgf_m2": n * r.Gamma, "norm_kpa": kgfM2ToKpa(n), "design_kpa": kgfM2ToKpa(n * r.Gamma), "gamma": r.Gamma})
		}
		return map[string]any{"input": w, "rows": rows, "norm_kgf_m2": a, "design_kgf_m2": b, "norm_kpa": kgfM2ToKpa(a), "design_kpa": kgfM2ToKpa(b), "gamma_equivalent": g}, func(p string, m wordReportMode) error { return ExportWeightWordMode(w, p, m) }, nil
	case "crane_placement":
		var in apiPlacementInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		out, e := CalculateCranePlacements(in.SpansMM, in.Trains)
		if e != nil {
			return nil, nil, e
		}
		return out, func(p string, m wordReportMode) error { return exportCranePlacementWordMode(out, p, m) }, nil
	case "site":
		var s Site
		if e := apiDecode(req.Input, &s); e != nil {
			return nil, nil, e
		}
		out, e := siteReportRows(s)
		if e != nil {
			return nil, nil, e
		}
		if len(out) == 0 {
			return nil, nil, fmt.Errorf("Нет исходных данных о местности")
		}
		return map[string]any{"input": s, "rows": out}, func(p string, m wordReportMode) error { return ExportSiteWordMode(s, p, m) }, nil
	case "catalog":
		var in apiCatalogInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		out, e := apiCatalog(in)
		return out, nil, e
	case "sp20":
		var in apiSP20Input
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		if in.Mode < 0 || in.Mode > 2 {
			return nil, nil, fmt.Errorf("mode: 0, 1, 2")
		}
		g, e := loadSP20Guide(filepath.Join(storageRoot(), "Catalog", "sp20_guide.json"))
		if e != nil {
			return nil, nil, e
		}
		for _, v := range g.Records {
			if v.ID != in.ID {
				continue
			}
			if v.Editable || v.Norm <= 0 {
				return nil, nil, fmt.Errorf("Для этой записи требуется ручной ввод, используйте temporary")
			}
			out, e := tempSP20Section(v, TempAreaMode(in.Mode), in.Area, in.Floors)
			if e != nil {
				return nil, nil, e
			}
			r := TempReport{Version: 1, Sections: []TempSelection{out}}
			return out, func(p string, m wordReportMode) error { return exportTempWordMode(r, p, m) }, nil
		}
		return nil, nil, fmt.Errorf("Неизвестный ID СП20: %s", in.ID)
	case "temporary":
		var in TempSelection
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		if in.Group == "" || in.Title == "" || in.Source == "" {
			return nil, nil, fmt.Errorf("Требуются group, title, source и данные выбранной нагрузки")
		}
		r := TempReport{Version: 1, Sections: []TempSelection{in}}
		if e := validateTempReport(r); e != nil {
			return nil, nil, e
		}
		return map[string]any{"selection": in, "details": tempSectionDetails(in)}, func(p string, m wordReportMode) error { return exportTempWordMode(r, p, m) }, nil
	case "project_read", "project_report":
		var in apiProjectInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		if !filepath.IsAbs(in.Path) {
			return nil, nil, fmt.Errorf("Требуется абсолютный путь проекта")
		}
		p, e := LoadProject(in.Path)
		if e != nil {
			return nil, nil, e
		}
		if e = projectCanOpen(p, false); e != nil {
			return nil, nil, e
		}
		if req.Operation == "project_read" {
			return p, nil, nil
		}
		r := p.selectedReport()
		return r, func(path string, m wordReportMode) error { return exportTempWordMode(r, path, m) }, nil
	case "climate_lookup":
		var in apiLookupInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		if strings.TrimSpace(in.Query) == "" {
			return nil, nil, fmt.Errorf("Требуется query")
		}
		rows := matchingRecords(climateRecords(), in.Query)
		if len(rows) > 100 {
			rows = rows[:100]
		}
		return map[string]any{"records": rows, "warning": climateZoneSource}, nil, nil
	case "seismic_lookup":
		var in apiLookupInput
		if e := apiDecode(req.Input, &in); e != nil {
			return nil, nil, e
		}
		q := strings.ToLower(strings.TrimSpace(in.Query))
		if q == "" {
			return nil, nil, fmt.Errorf("Требуется query")
		}
		loadSeismicCatalog()
		rows := []SeismicRecord{}
		for _, v := range seismicCatalog {
			if strings.Contains(strings.ToLower(v.Place+" "+v.Region), q) {
				rows = append(rows, v)
				if len(rows) == 100 {
					break
				}
			}
		}
		return map[string]any{"records": rows, "status": seismicCatalogStatus, "source": seismicNorm}, nil, nil
	default:
		return nil, nil, fmt.Errorf("Неизвестная operation: %s; используйте describe", req.Operation)
	}
}
func apiExecute(data []byte, version string) (out apiResponse) {
	out = apiResponse{APIVersion: ebalaAPIVersion, Ebala: version}
	defer func() {
		if v := recover(); v != nil {
			out.OK = false
			out.Result = nil
			out.Report = ""
			out.Error = fmt.Sprintf("Ошибка вычисления: %v", v)
		}
	}()
	var r apiRequest
	if e := apiDecode(data, &r); e != nil {
		out.Error = e.Error()
		return
	}
	out.Operation = r.Operation
	if r.APIVersion != ebalaAPIVersion {
		out.Error = "Требуется api_version: 1"
		return
	}
	mode, e := apiReportMode(r.Report)
	if e != nil {
		out.Error = e.Error()
		return
	}
	result, export, e := apiCalculate(r)
	if e != nil {
		out.Error = e.Error()
		return
	}
	if r.Report != nil {
		if export == nil {
			out.Error = "Для этой операции Word не предусмотрен"
			return
		}
		// Reserve a new file without overwriting an existing document.
		f, e := os.OpenFile(r.Report.Path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			out.Error = e.Error()
			return
		}
		f.Close()
		if e = export(r.Report.Path, mode); e != nil {
			os.Remove(r.Report.Path)
			out.Error = e.Error()
			return
		}
		out.Report = r.Report.Path
	}
	out.OK = true
	out.Result = result
	return
}

// GUI executable is also a file-based CLI; no console or windows needed.
func apiCLI(args []string, version string) int {
	if len(args) != 2 || !filepath.IsAbs(args[0]) || !filepath.IsAbs(args[1]) || strings.EqualFold(filepath.Clean(args[0]), filepath.Clean(args[1])) {
		return 2
	}
	// Reserve the response before doing any work; never replace other files.
	f, e := os.OpenFile(args[1], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return 2
	}
	defer f.Close()
	data, e := os.ReadFile(args[0])
	var out apiResponse
	if e != nil {
		out = apiResponse{APIVersion: ebalaAPIVersion, Ebala: version, Error: e.Error()}
	} else {
		out = apiExecute(data, version)
	}
	b, e := json.MarshalIndent(out, "", "  ")
	if e != nil {
		out.OK = false
		out.Result = nil
		out.Error = e.Error()
		b, _ = json.MarshalIndent(out, "", "  ")
	}
	if _, e = f.Write(append(b, '\n')); e != nil {
		return 2
	}
	if !out.OK {
		return 1
	}
	return 0
}
