package pkg

import "strings"

// MarshalYAML customizes the serialization of Field so empty attribute blocks
// are omitted and keys follow the documented DSL conventions.
func (f *Field) MarshalYAML() (interface{}, error) {
	if f == nil {
		return nil, nil
	}

	type fieldYAML struct {
		Type                  string                 `yaml:"type"`
		Key                   string                 `yaml:"key,omitempty"`
		Title                 string                 `yaml:"title,omitempty"`
		Description           string                 `yaml:"description,omitempty"`
		Value                 interface{}            `yaml:"value,omitempty"`
		Options               []*Option              `yaml:"options,omitempty"`
		Validation            []*Validation          `yaml:"validation,omitempty"`
		Required              bool                   `yaml:"required,omitempty"`
		InputAttributes       *InputAttributes       `yaml:"input_attributes,omitempty"`
		TextAttributes        *TextAttributes        `yaml:"text_attributes,omitempty"`
		SelectAttributes      *SelectAttributes      `yaml:"select_attributes,omitempty"`
		MultiSelectAttributes *MultiSelectAttributes `yaml:"multi_select_attributes,omitempty"`
		ConfirmAttributes     *ConfirmAttributes     `yaml:"confirm_attributes,omitempty"`
		NoteAttributes        *NoteAttributes        `yaml:"note_attributes,omitempty"`
		FilePickerAttributes  *FilePickerAttributes  `yaml:"file_picker_attributes,omitempty"`
	}

	filteredValidation := make([]*Validation, 0, len(f.Validation))
	required := false
	for _, v := range f.Validation {
		if v == nil {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(v.Condition), "required") {
			required = true
			continue
		}
		filteredValidation = append(filteredValidation, v)
	}

	out := fieldYAML{
		Type:                  f.Type,
		Key:                   f.Key,
		Title:                 f.Title,
		Description:           f.Description,
		Value:                 f.Value,
		Options:               f.Options,
		Validation:            filteredValidation,
		Required:              required,
		InputAttributes:       f.InputAttributes,
		TextAttributes:        f.TextAttributes,
		SelectAttributes:      f.SelectAttributes,
		MultiSelectAttributes: f.MultiSelectAttributes,
		ConfirmAttributes:     f.ConfirmAttributes,
		NoteAttributes:        f.NoteAttributes,
		FilePickerAttributes:  f.FilePickerAttributes,
	}

	return out, nil
}
