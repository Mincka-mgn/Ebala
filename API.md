# Ebala API v1

Интерфейс предназначен для инженерной работы ассистента с установленной Windows-программой. Один EXE запускает обычное окно или расчёт без окна. Сервер, порт, сеть, ключи, Python и установка дополнительных пакетов не нужны. В другом диалоге сначала прочитать актуальные PROJECT.md и API.md на Project23, затем использовать доступный инструмент удалённого исполнения PowerShell (Desktop Commander). Не считать, что доступ к компьютеру имеется автоматически. Работать через текущий EXE с комплектом ресурсов. Не подменять вычисления программы собственными формулами.

## Запуск

Пример PowerShell (файлы UTF-8, в JSON десятичная точка):
~~~powershell
$exe = 'C:\Ebala\Build\Ebala_0.65.23\Ebala_0.65.23.exe'
$dir = 'C:\Ebala\API'
New-Item -ItemType Directory -Force $dir | Out-Null
$id = [guid]::NewGuid().ToString('N')
$req = Join-Path $dir "$id.request.json"
$res = Join-Path $dir "$id.response.json"
$obj = @{api_version=1; operation='describe'}
[IO.File]::WriteAllText($req, ($obj | ConvertTo-Json -Depth 100), (New-Object Text.UTF8Encoding($false)))
$p = Start-Process -FilePath $exe -ArgumentList @('--api', ('"'+$req+'"'), ('"'+$res+'"')) -Wait -PassThru
if (Test-Path $res) { Get-Content $res -Encoding UTF8 -Raw }
"Exit: $($p.ExitCode)"
~~~
Для другой сборки брать её EXE из актуального PROJECT.md. Использовать абсолютные пути. Ответ и отчёт должны быть новыми файлами; каталоги заранее создать. Существующие файлы не перезаписываются. Для каждого вызова использовать новое имя. Не считывать ответ, пока процесс не завершился. Exit 0: успех, 1: ошибка запроса/расчёта, 2: неверные пути/аргументы или ошибка записи. Проверять также ok. Не использовать stdout GUI-программы. JSON: api_version, operation, input, необязательный report = {"path":"C:\\...\\report.docx","mode":"brief"} либо full. Ответ: api_version, ebala_version, ok, operation, result, report или error. Неизвестные поля отклоняются. Ошибка не разрешает ассистенту угадывать недостающие исходные данные. Не запускать GUI при расчёте через API.

## Операции

describe — перечень операций, точные JSON-имена и типы полей моделей (включая выходные/экспериментальные поля; это не список обязательных полей). Сами модели совпадают с исходниками, а не новым набором формул.
snow — SnowCalc -> исходные/расчётные данные, все загружения, интервалы, полярная сетка, коэффициенты и нагрузки; Word.
wind — WindInput -> все варианты и зоны/профили, как в UI CalculateWindVariants; Word.
ice — IceLoadCalc -> точки по высоте и нагрузки; Word.
weight — WeightCalc -> строки и итог в кгс/м² и кПа; Word.
crane_placement — спаны и колёсные силы -> экстремальные расстановки, реакции/усилия, предупреждения; Word.
site — заданные инженером параметры местности -> таблица параметров; Word.
catalog — справочники sp20 / temporary / cranes (только данные).
sp20 — запись справочника СП20 по ID и снижение по грузовой площади; Word.
temporary — уже выбранная запись TempSelection, с данными и источником, -> штатные пояснения и Word; не автоматический подбор оборудования или новые формулы.
project_read — чтение существующего файла .ebala/JSON без изменения.
project_report — данные общей ведомости сохранённых расчётов, опционально Word; не пересчитывает проект, не изменяет файл.
climate_lookup / seismic_lookup — поиск справочных записей по query, до 100 строк. Районы и сейсмичность утверждает инженер; результаты поиска не являются определением района по координатам. В климатическом справочнике предварительные данные сверять по картам. Не использовать как окончательное районирование.

## Исходные данные и примеры

Все примеры условные, не применять их значения по умолчанию к реальному объекту. Неизвестные величины уточнять. В запросе числа JSON, не строки. Все единицы ниже относятся к API, а не к отображаемым единицам интерфейса.

### Снег
~~~json
{"api_version":1,"operation":"snow","input":{"shape":"gable","region":"III","ground_kpa":1.5,"terrain":"В","gamma":1.4,"span_m":24,"width_m":30,"roof_height_m":8,"slope_mode":"angle","angle_degrees":20,"january_temp_set":true,"january_temp_c":-8,"wind_exposed":false,"warm_roof_with_draining":false}}
~~~
region — утверждённый район/источник, ground_kpa — Sg, фактическое значение обязательно, включая уточнение по приложению К или высоте при необходимости. terrain А/В/С кириллицей; gamma 1.4. span_m — пролёт, width_m — длина; для круглого покрытия оба равны диаметру; slope_mode angle/height; rise_m — стрела подъёма, roof_height_m — до конька; height_step_m — высота фонаря, перепада или парапета по схеме; skylight_width_m — ширина фонаря (для sphere_cone специальная геометрия, см. исходники); count — число пролётов, для multi_gable/multi_vault/shed span_m относится к одному пролёту. Для второго пролёта right_roof: shape, span_m, width_m, angle_degrees/rise_m, slope_mode, edge_level_m, ridge_height_m; для фонаря lantern_height_m, lantern_rise_m, skylight_width_m. Для обычного перепада задать уровни кромок, не выдумывать их из высоты до конька. step_gap_m — разрыв. Для hanging нужен hanging_width_m. Дополнительные схемы shape=superstructure и shape=snow_slide имеют вложенные b14/slide. Поля b14: A, B, H, H1 (м), S0 (кПа), Beta (градусы), AdjacentParapet (bool). Поля slide: S0 (кПа), Alpha (градусы), Length (м), Friction, Material, FrictionSource. Material: 0 листовая сталь, 1 фальцевая сталь, 2 алюминий, 3 стекло, 4 ПВХ, 5 дерево/сухой снег, 6 дерево/влажный снег, 7 лёд, 8 металлочерепица, 9 керамическая черепица, 10 иной материал с заданными Friction и FrictionSource. См. describe и исходники; не применять непроверенную постановку без инженерного согласования. Не подавать roof_assembly, left_transport, transport_geometry, lower_canopy: отложено. Коэффициенты ce/ct определяет ядро; флаги январской температуры/ветра указывают наличие данных, а не автоматически подставляют климат. Тепловой флаг только при выполнении условий СП.

result.calculation.cases — полный исходный расчётный результат. result.loads имеет case_index (индекс с нуля), roof_group, lantern_group/zone, индивидуальные ce/ct/gamma, ground_kpa, norm_kpa_per_mu и design_kpa_per_mu. intervals и cross_intervals — x1_m/x2_m, mu1/mu2, нормативные и расчётные ординаты в кПа, пониженные только когда применимы. Для polar: radius_m, beta_degrees, mu, zone; умножать mu на коэффициенты нагрузки из соответствующего case_index; не усреднять зоны. Сохранять plan_mask, sector, local_roof и группы; обязательно читать result.warnings и formula_lines. Не суммировать независимые варианты. Зоны A/B/C одного lantern_group совместны. При перепаде верхняя и нижняя группы сочетаются по правилу ядра; при разрыве более 1,5 м независимы. Не складывать местный мешок с базовым загружением. Для специальных B14 и slide результат в calculation.b14_result или calculation.slide_result; slide — сила, не давление. Уточнение 1,1 для прогонов по прим.4 п.10.4 см. Word. При необходимости читать полный Word, а не делать выводы только из одной ординаты.

### Ветер
~~~json
{"api_version":1,"operation":"wind","input":{"region":"III","terrain":"B","geometry":"building","height_m":20,"depth_m":30,"rho_m":24,"z_m":20,"gamma_f":1.4,"pulse_mode":"mean","roof_span_m":24,"roof_length_m":30,"roof_rise_m":2,"profile_step_m":2.5}}
~~~
region — Ia/I–VII (латиницей), terrain A/B/C, height_m — высота, rho_m — поперечный размер L, depth_m — размер B, roof_span_m/roof_length_m — габариты покрытия, roof_rise_m — подъём. Для ручного давления manual_w0=true, w0_kpa и указание источника отдельно. geometry building или free_wall; pulse_mode mean или nonresonant (инженер выбирает); CalculateWindVariants не реализует полноценную динамику резонансных сооружений. Не интерпретировать как динамический расчёт. Выходные давления в Па, включая mean_pa, norm_pa, design_pa. Сохранять знаки, направления, зоны, профили, warnings, data_version/data_sha256. Другие формы и поля смотреть describe и wind_variants.go, wind_engine.go; не подменять аэродинамические коэффициенты произвольными.

### Гололёд
~~~json
{"api_version":1,"operation":"ice","input":{"region":"III","base_thickness_mm":10,"shape":"round","diameter_mm":20,"height_start_m":5,"height_end_m":30,"height_step_m":5,"high_zone":"ordinary"}}
~~~
round — круглые элементы, результат Н/м; surface_small/surface_study — Па. high_zone ordinary/asian_I/special. Для специальных изысканий указывать base_from_study и study_reference, требуемые high_values_mm; wind — отдельные входные данные, схема из describe. Не путать ветровую составляющую с гололёдной. Не принимать один район за другой.

### Собственный вес
~~~json
{"api_version":1,"operation":"weight","input":{"name":"Покрытие","rows":[{"name":"Стяжка","kind":"layer","thickness":50,"density":2000,"gamma":1.3},{"name":"Мембрана","kind":"direct","g_norm":5,"gamma":1.2}]}}
~~~
layer: thickness мм, density кг/м³; direct: g_norm кгс/м². gamma — коэффициент надёжности каждого слоя. Не задавать толщину в метрах и не путать кПа с кгс/м².

### Расстановка кранов
~~~json
{"api_version":1,"operation":"crane_placement","input":{"spans_mm":[6000,12000],"trains":[{"Name":"Кран 1","WheelXMM":[0,3000],"ForcesKN":[80,80],"OverallMM":4000}]}}
~~~
WheelXMM — координаты колёс на одной нитке от первого, ForcesKN — нормативные кН, OverallMM — габаритная длина. Проверить геометрию по паспорту. Не считать результат проверкой балки на прочность/усталость; предупреждения ядра обязательны.

### СП20 и справочники
~~~json
{"api_version":1,"operation":"catalog","input":{"catalog":"sp20","query":"жил","limit":30}}
~~~
Сначала получить запись ID, затем sp20 input: {"id":"<фактический ID>","mode":0} или mode 1 (одно перекрытие, area_m2), mode 2 (несколько, area_m2, floors). Для редактируемых/технологических нагрузок задать действительные параметры через temporary; результат temporary воспроизводит штатное описание выбранной нагрузки, не проверяет нормативность произвольных параметров. Для temporary каталог возвращает записи с группой/названием/источником/params/wheels, передать выбранную запись в формате TempSelection, убрав id и code. Для cranes получить весь установленный JSON без фильтра, использовать паспортные данные, не придумывать нагрузки.

### Местность и проект
~~~json
{"api_version":1,"operation":"site","input":{"place":"Условный объект","snow_zone":"III","snow_ground_kpa":1.5,"wind_zone":"II","ice_zone":"III","climate_january_set":true,"climate_january_c":-8}}
~~~
project_read/project_report input {"path":"C:\\...\\project.ebala"}; для Word добавить report. Отчёт использует сохранённые блоки по действующим правилам общей ведомости; данные не пересчитываются. Убедиться в актуальности сохранённых расчётов. Справочный поиск: {"api_version":1,"operation":"climate_lookup","input":{"query":"Краснодар"}} или seismic_lookup. Карты и районирование остаются ответственностью инженера.

## Ограничения

API не добавляет новых расчётных возможностей. Действуют ограничения ядра и предупреждения PROJECT.md; успешный JSON не означает инженерной приёмки всех математических постановок. Excel, экспериментальный многопролётный конструктор, расширенные параметры снегопереноса не являются функциями API v1. Нет API изменения GUI, автосохранения или сетевого доступа. Не использовать произвольные исходные данные из примеров. Для нестандартной схемы обратиться к инженеру и соответствующему СП, а не угадывать поля. Для новых диалогов обязательны describe и чтение API.md, если схема/единица неясна.
