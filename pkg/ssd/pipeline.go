package ssd

import "context"

// TransformPipeline applies a series of transformations to the input data.
// It first applies the afferent function to obtain clean data,
// then applies the transform function to obtain the result,
// and finally applies the efferent function to obtain the output.
func TransformPipeline[Raw any, Clean any, Result any, Out any](ctx context.Context, raw Raw, afferent func(context.Context, Raw) (Clean, error), transform func(context.Context, Clean) (Result, error), efferent func(context.Context, Result) (Out, error)) (Out, error) {

	var zero Out

	cleanData, err := afferent(ctx, raw)

	if err != nil {
		return zero, err
	}

	transformed, err := transform(ctx, cleanData)

	if err != nil {
		return zero, err
	}

	return efferent(ctx, transformed)
}
