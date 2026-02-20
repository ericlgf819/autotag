package manifest

import "errors"

func (reader *SimpleManifestReader) Init(path string, concreteReader AzureTagReader) error {
	if concreteReader == nil {
		return errors.New("concreteReader cannot be nil")
	}
	reader.sourceFilePath = path
	reader.azureTagReader = concreteReader

	var err error
	reader.tagDataStore, err = concreteReader.ReadFile(path)

	return err
}

func (reader *SimpleManifestReader) Get(key string) (string, error) {
	val, ok := reader.tagDataStore[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return val, nil
}
