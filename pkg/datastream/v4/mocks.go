//revive:disable:exported

package v4

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type Mock struct {
	mock.Mock
}

var _ DS = &Mock{}

func (m *Mock) ListStreams(ctx context.Context, params ListStreamsRequest) (*ListStreamsResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*ListStreamsResponse), args.Error(1)
}

func (m *Mock) CreateStream(ctx context.Context, params CreateStreamRequest) (*CreateStreamResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*CreateStreamResponse), args.Error(1)
}

func (m *Mock) GetStream(ctx context.Context, params GetStreamRequest) (*GetStreamResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*GetStreamResponse), args.Error(1)
}

func (m *Mock) ReplaceStream(ctx context.Context, params ReplaceStreamRequest) (*ReplaceStreamResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*ReplaceStreamResponse), args.Error(1)
}

func (m *Mock) PatchStream(ctx context.Context, params PatchStreamRequest) (*PatchStreamResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*PatchStreamResponse), args.Error(1)
}

func (m *Mock) DeleteStream(ctx context.Context, params DeleteStreamRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *Mock) ActivateStream(ctx context.Context, params ActivateStreamRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *Mock) DeactivateStream(ctx context.Context, params DeactivateStreamRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *Mock) ListActivationHistory(ctx context.Context, params ListActivationHistoryRequest) (*ListActivationHistoryResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*ListActivationHistoryResponse), args.Error(1)
}

func (m *Mock) ListFields(ctx context.Context, params ListFieldsRequest) (*ListFieldsResponse, error) {
	args := m.Called(ctx, params)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*ListFieldsResponse), args.Error(1)
}
