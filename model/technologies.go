package model

type Technology struct {
	IconBase `bson:",inline" json:",inline"`
	Type     string `bson:"type" json:"type"`
	Display  bool   `bson:"display,omitempty" json:"display,omitempty"`
}
