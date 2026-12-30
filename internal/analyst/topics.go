package analyst

import "learnloop/internal/model"

// Topic is a catalog entry. Only a submitted Writing reveals scoring evidence.
type Topic struct {
	ID     string        `json:"id"`
	Area   string        `json:"area"`
	Kind   string        `json:"kind"`
	Title  string        `json:"title"`
	Guided bool          `json:"guided"`
	Needs  []string      `json:"needs"`
	Work   model.Writing `json:"-"`
}

func Topics() []Topic {
	var topics []Topic
	topics = append(topics, webCases()...)
	topics = append(topics, embeddedCases()...)
	topics = append(topics, mobileCases()...)
	topics = append(topics, dataCases()...)
	topics = append(topics, servicesCases()...)
	topics = append(topics, cpsCases()...)
	topics = append(topics, essay1()...)
	topics = append(topics, essay2()...)
	topics = append(topics, essay3()...)
	topics = append(topics, essay4()...)
	topics = append(topics, essay5()...)
	topics = append(topics, essay6()...)
	topics = append(topics, essay7()...)
	topics = append(topics, essay8()...)
	topics = append(topics, essay9()...)
	return topics
}

func scenario(id, area, title, brief string, guided bool, needs []string, trace []model.Observation, items ...model.WrittenItem) Topic {
	return Topic{ID: id, Area: area, Kind: Case, Title: title, Guided: guided, Needs: needs, Work: model.Writing{
		Kind: Case, MaterialID: id, Target: area, Title: title, Version: 1, Brief: brief, Trace: trace, Items: items, Guided: guided, Source: "LearnLoop 原创案例 · " + id,
	}}
}

func part(prompt string, points ...model.RubricPoint) model.WrittenItem {
	return model.WrittenItem{Prompt: prompt, Points: points}
}

func point(target, name, reference string, score int) model.RubricPoint {
	return model.RubricPoint{ID: target, Target: target, Name: name, Reference: reference, Score: score}
}
