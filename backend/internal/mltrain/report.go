package mltrain

import (
	"fmt"
	"sort"
	"strings"

	"sps/internal/ml"
)

// num prints a number with a decimal comma, as in the other notes.
func num(v float64, digits int) string {
	return strings.Replace(fmt.Sprintf("%.*f", digits, v), ".", ",", 1)
}

func ci(i ml.Interval) string { return "[" + num(i.Low, 3) + "; " + num(i.High, 3) + "]" }

var featureText = map[string]string{
	"cum_gpa":     "накопленный GPA прошлых семестров (нет истории — 2,5)",
	"gpa_change":  "изменение GPA за два последних семестра",
	"attendance":  "посещаемость до середины семестра, % (нет записей — 80)",
	"prior_debts": "число прошлых долгов",
	"rk1_mean":    "средний РК1 по предметам, баллы (нет оценок — 60)",
	"rk1_missing": "доля предметов без оценки РК1",
	"points":      "баллы за достижения (не больше предела из настроек рейтинга)",
}

func metricsTable(b *strings.Builder, a, r ml.Metrics, aName, rName string) {
	fmt.Fprintf(b, "| Метрика | %s | %s |\n|---|---|---|\n", aName, rName)
	fmt.Fprintf(b, "| AUC (95%% интервал) | %s %s | %s %s |\n", num(a.AUC, 3), ci(a.AUCCI), num(r.AUC, 3), ci(r.AUCCI))
	fmt.Fprintf(b, "| PR-AUC | %s | %s |\n", num(a.PRAUC, 3), num(r.PRAUC, 3))
	// The rules give an integer score, not a probability: Brier is defined for the model only.
	fmt.Fprintf(b, "| Brier | %s | — |\n", num(*a.Brier, 3))
	fmt.Fprintf(b, "| Порог | %s | %s |\n", num(a.Threshold, 2), num(r.Threshold, 0))
	fmt.Fprintf(b, "| Precision | %s | %s |\n", num(a.Precision, 3), num(r.Precision, 3))
	fmt.Fprintf(b, "| Recall | %s | %s |\n", num(a.Recall, 3), num(r.Recall, 3))
	fmt.Fprintf(b, "| F1 | %s | %s |\n", num(a.F1, 3), num(r.F1, 3))
	fmt.Fprintf(b, "| Матрица (TP / FP / TN / FN) | %d / %d / %d / %d | %d / %d / %d / %d |\n\n",
		a.Confusion.TP, a.Confusion.FP, a.Confusion.TN, a.Confusion.FN,
		r.Confusion.TP, r.Confusion.FP, r.Confusion.TN, r.Confusion.FN)
}

// Report renders docs/thesis-notes/ml.md. demo may be nil when the database was not available.
func Report(a ml.Artifact, demo *Demo) string {
	var b strings.Builder
	b.WriteString("# Модель риска (ML): заметки для диплома\n\n")
	b.WriteString("Файл создаёт команда `api ml-train`; руками не правится. Повторный запуск даёт тот же `internal/ml/model.json` байт в байт.\n\n")

	b.WriteString("## 1. Что делает модель\n")
	b.WriteString("Оценивает вероятность того, что студент закончит семестр хотя бы с одним новым долгом (итог ниже порога `debt_below`) или с GPA семестра ниже `gpa_low`. Оценка строится по данным **до середины семестра**. Это логистическая регрессия: `p = σ(b + Σ wᵢ·zᵢ)`, где `zᵢ` — стандартизованные признаки. Метод переключается в настройках (`risk_method`: RULES по умолчанию или ML); уровень по модели берётся из порогов `risk_ml`.\n\n")

	b.WriteString("## 2. Данные: только синтетические\n")
	fmt.Fprintf(&b, "Реальных студентов для обучения нет, поэтому модель обучена на **сгенерированной когорте** (%d студенто-семестров, зерно %d) и проверена на **независимой** когорте (%d, зерно %d). ", a.Data.TrainN, a.Data.TrainSeed, a.Data.TestN, a.Data.TestSeed)
	b.WriteString("Генератор знает только про студентов, не про правила риска: скрытые «способности» и «вовлечённость» (корреляция ")
	fmt.Fprintf(&b, "%s) определяют оценки, посещаемость, долги и баллы, плюс случайный шок семестра. Доля положительного исхода в обучающей когорте — %s%%. Параметры: %d предмета в семестре, %d занятий, срез на %d неделе из 16, долг — итог ниже %s, провал — GPA семестра ниже %s.\n\n",
		num(a.Data.Cohort.Correlation, 1), num(100*a.Data.PositiveRate, 1), a.Data.Cohort.Courses, a.Data.Cohort.Sessions,
		a.Data.Cohort.CutoffWeek, num(a.Data.Cohort.DebtBelow, 0), num(a.Data.Cohort.GPALow, 1))
	b.WriteString("**Честное ограничение:** метрики ниже показывают, что модель умеет учиться на этой синтетике, а не что она предскажет реальных студентов. Перед боевым использованием нужны реальные данные вуза и повторное обучение.\n\n")

	b.WriteString("## 3. Признаки\n| № | Признак | Смысл | Вес (стандартизованный) |\n|---|---|---|---|\n")
	for i, f := range a.Features {
		fmt.Fprintf(&b, "| %d | `%s` | %s | %s |\n", i+1, f, featureText[f], num(a.Model.Weights[i], 3))
	}
	fmt.Fprintf(&b, "\nСвободный член: %s. Положительный вес повышает вероятность проблемы.\n\n", num(a.Model.Bias, 3))

	b.WriteString("## 4. Обучение\n")
	fmt.Fprintf(&b, "Полный градиентный спуск (шаг %s, %d эпох) с L2-штрафом; сила штрафа выбрана 5-кратной кросс-валидацией **только на обучающей когорте** из набора {0; 0,0005; 0,005; 0,05}: выбрано **%s**, средний AUC по свёрткам %s. Порог по вероятности (%s) выбран по максимуму F1 на внефолдовых предсказаниях той же кросс-валидации. Тестовая когорта использовалась один раз, для оценки.\n\n",
		num(a.Options.LearningRate, 2), a.Options.Epochs, num(a.Options.L2, 4), num(a.CVAUC, 3), num(a.Threshold, 2))

	b.WriteString("## 5. Результат на независимой синтетической когорте\n")
	fmt.Fprintf(&b, "Строки: %d, положительных исходов: %d. Правила оценены на тех же строках теми же входными данными (GPA, посещаемость, долги), порог — уровень MEDIUM и выше (балл ≥ %d).\n\n", a.Test.N, a.Test.Positives, RulesThreshold)
	metricsTable(&b, a.Test, a.Baseline, "ML", "Правила")
	b.WriteString("Правила не видят оценок РК1 — это главное отличие модели; модель получает их и поэтому лучше находит студентов, у которых ещё нет долгов и GPA хороший, но семестр складывается плохо.\n\n")

	b.WriteString("## 6. Проверка на демо-базе\n")
	switch {
	case demo == nil:
		b.WriteString("База данных при обучении не использовалась (запуск без `--demo`).\n\n")
	case demo.Note != "":
		fmt.Fprintf(&b, "Семестр «%s»: %s.\n\n", demo.Semester, demo.Note)
	default:
		fmt.Fprintf(&b, "Прошлый семестр демо-базы («%s»), срез на середине (%s), n = %d студентов, из них с плохим исходом %d. Исход считается по реальным итогам и шкале из базы. Выборка маленькая, поэтому интервалы широкие; это проверка работоспособности, а не доказательство качества.\n\n",
			demo.Semester, demo.Cutoff.Format("02.01.2006"), demo.N, demo.Positives)
		metricsTable(&b, demo.ML, demo.Rules, "ML", "Правила")
	}

	b.WriteString("## 7. Объяснимость\n")
	b.WriteString("Для одного студента вклад признака в логит равен `wᵢ·zᵢ`; страница декана «Модель риска» показывает такие вклады. Самые влиятельные признаки по модулю веса: ")
	type fw struct {
		name string
		w    float64
	}
	var ws []fw
	for i, f := range a.Features {
		ws = append(ws, fw{f, a.Model.Weights[i]})
	}
	sort.SliceStable(ws, func(i, j int) bool { return abs(ws[i].w) > abs(ws[j].w) })
	for i := 0; i < 3 && i < len(ws); i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "`%s` (%s)", ws[i].name, num(ws[i].w, 2))
	}
	b.WriteString(".\n")
	return b.String()
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
