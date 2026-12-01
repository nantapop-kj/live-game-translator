package ocr

import "context"

type Mock struct{}

func (Mock) Recognize(ctx context.Context, input Input) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	return input.Hint, nil
}

func (Mock) Close() error {
	return nil
}
