package routers

import (
	"bytes"
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type mockStore struct {
	input       *s3.PutObjectInput
	body        []byte
	err         error
	getErr      error
	getInput    *s3.GetObjectInput
	contentType *string
	listInput   *s3.ListObjectsV2Input
	listOutput  *s3.ListObjectsV2Output
	listErr     error
	deleteInput *s3.DeleteObjectInput
	deleteErr   error
}

func (m *mockStore) ListObjectsV2(_ context.Context, input *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	m.listInput = input
	if m.listErr != nil {
		return nil, m.listErr
	}
	if m.listOutput == nil {
		return &s3.ListObjectsV2Output{}, nil
	}
	return m.listOutput, nil
}

func (m *mockStore) DeleteObject(_ context.Context, input *s3.DeleteObjectInput, _ ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	m.deleteInput = input
	if m.deleteErr != nil {
		return nil, m.deleteErr
	}
	return &s3.DeleteObjectOutput{}, nil
}

func (m *mockStore) GetObject(_ context.Context, input *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	m.getInput = input
	if m.getErr != nil {
		return nil, m.getErr
	}
	return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(m.body)), ContentType: m.contentType}, nil
}

func (m *mockStore) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	m.input = input
	var err error
	m.body, err = io.ReadAll(input.Body)
	if err != nil {
		return nil, err
	}
	return &s3.PutObjectOutput{}, m.err
}
