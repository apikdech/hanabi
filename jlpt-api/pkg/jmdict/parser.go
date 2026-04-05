package jmdict

import (
	"encoding/xml"
	"io"
)

type JMdict struct {
	Entries []Entry `xml:"entry"`
}

type Entry struct {
	EntSeq string  `xml:"ent_seq"`
	KEle   []KEle  `xml:"k_ele"`
	REle   []REle  `xml:"r_ele"`
	Sense  []Sense `xml:"sense"`
}

type KEle struct {
	Keb string `xml:"keb"`
}

type REle struct {
	Reb string `xml:"reb"`
}

type Sense struct {
	Gloss []Gloss  `xml:"gloss"`
	Pos   []string `xml:"pos"`
	Misc  []string `xml:"misc"`
}

type Gloss struct {
	Content string `xml:",chardata"`
}

func Parse(r io.Reader) (*JMdict, error) {
	var dict JMdict
	decoder := xml.NewDecoder(r)
	if err := decoder.Decode(&dict); err != nil {
		return nil, err
	}
	return &dict, nil
}

func (e *Entry) GetJlptLevel() int {
	for _, sense := range e.Sense {
		for _, misc := range sense.Misc {
			switch misc {
			case "jlpt-n1":
				return 1
			case "jlpt-n2":
				return 2
			case "jlpt-n3":
				return 3
			case "jlpt-n4":
				return 4
			case "jlpt-n5":
				return 5
			}
		}
	}
	return 0
}

func (e *Entry) GetKanji() string {
	if len(e.KEle) > 0 {
		return e.KEle[0].Keb
	}
	return ""
}

func (e *Entry) GetReading() string {
	if len(e.REle) > 0 {
		return e.REle[0].Reb
	}
	return ""
}

func (e *Entry) GetMeanings() []string {
	var meanings []string
	for _, sense := range e.Sense {
		for _, gloss := range sense.Gloss {
			meanings = append(meanings, gloss.Content)
		}
	}
	return meanings
}

func (e *Entry) GetPos() []string {
	var pos []string
	for _, sense := range e.Sense {
		pos = append(pos, sense.Pos...)
	}
	return pos
}
