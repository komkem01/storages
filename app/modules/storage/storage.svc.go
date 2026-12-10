package storage

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"storage/app/modules/entities/ent"
	entitiesinf "storage/app/modules/entities/inf"
	"storage/internal/config"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	Endpoint             string `conf:"required"`
	AccessKeyId          string `conf:"required"`
	SecretAccessKey      string `conf:"required"`
	BucketName           string `conf:"required"`
	UseSSL               bool
	Region               string
	VirtualHostStyle     bool   // Railway Buckets: true, local MinIO: false
	ApiKey               string `conf:"required"`
	PublicBaseUrl        string
	PresignExpireSeconds int64
	MaxUploadBytes       int64
}

// MaxPresignTTL is the MinIO/S3 upper limit for presigned URLs.
const MaxPresignTTL = 7 * 24 * time.Hour

type Options struct {
	*config.Config[Config]
	tracer trace.Tracer
	ent    entitiesinf.StorageEntity
}

type Service struct {
	*Options
	minio *minio.Client
}

func newService(opt *Options) *Service {
	if opt.Val.PresignExpireSeconds <= 0 {
		opt.Val.PresignExpireSeconds = 900
	}
	if opt.Val.MaxUploadBytes <= 0 {
		opt.Val.MaxUploadBytes = 50 << 20
	}

	// Railway gives ENDPOINT as a full URL (https://...); minio wants host only.
	if u, err := url.Parse(opt.Val.Endpoint); err == nil && u.Host != "" {
		opt.Val.Endpoint = u.Host
		opt.Val.UseSSL = u.Scheme == "https"
	}

	lookup := minio.BucketLookupPath
	if opt.Val.VirtualHostStyle {
		lookup = minio.BucketLookupDNS
	}

	client, err := minio.New(opt.Val.Endpoint, &minio.Options{
		Creds:        credentials.NewStaticV4(opt.Val.AccessKeyId, opt.Val.SecretAccessKey, ""),
		Secure:       opt.Val.UseSSL,
		Region:       opt.Val.Region,
		BucketLookup: lookup,
	})
	if err != nil {
		panic(err)
	}

	svc := &Service{
		Options: opt,
		minio:   client,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := svc.ensureBucket(ctx); err != nil {
		panic(err)
	}

	return svc
}

func (s *Service) Upload(ctx context.Context, fileName string, contentType string, fileSize int64, reader io.Reader) (*ent.Storage, error) {
	safeName := sanitizeFileName(fileName)
	objectKey := fmt.Sprintf("%s/%s-%s", time.Now().UTC().Format("2006/01/02"), uuid.NewString(), safeName)

	putInfo, err := s.minio.PutObject(ctx, s.Val.BucketName, objectKey, reader, fileSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return nil, err
	}

	storage := &ent.Storage{
		ID:        uuid.New(),
		Provider:  "Railway",
		Bucket:    s.Val.BucketName,
		Path:      objectKey,
		URL:       s.publicURL(objectKey),
		FileSize:  putInfo.Size,
		MimeType:  contentType,
		ShortCode: randomShortCode(8),
	}

	created, err := s.ent.CreateStorage(ctx, storage)
	if err != nil {
		// don't leave an orphan object without a DB record
		_ = s.minio.RemoveObject(context.WithoutCancel(ctx), s.Val.BucketName, objectKey, minio.RemoveObjectOptions{})
		return nil, err
	}
	return created, nil
}

func (s *Service) Presign(ctx context.Context, storageID uuid.UUID, ttl time.Duration) (string, *ent.Storage, error) {
	if ttl <= 0 {
		ttl = time.Duration(s.Val.PresignExpireSeconds) * time.Second
	}

	storage, err := s.ent.GetStorageByID(ctx, storageID)
	if err != nil {
		return "", nil, err
	}

	url, err := s.minio.PresignedGetObject(ctx, storage.Bucket, storage.Path, ttl, nil)
	if err != nil {
		return "", nil, err
	}

	return url.String(), storage, nil
}

func (s *Service) ensureBucket(ctx context.Context) error {
	exists, err := s.minio.BucketExists(ctx, s.Val.BucketName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return s.minio.MakeBucket(ctx, s.Val.BucketName, minio.MakeBucketOptions{})
}

func (s *Service) publicURL(objectKey string) string {
	if s.Val.PublicBaseUrl != "" {
		return strings.TrimRight(s.Val.PublicBaseUrl, "/") + "/" + objectKey
	}

	scheme := "http"
	if s.Val.UseSSL {
		scheme = "https"
	}

	return fmt.Sprintf("%s://%s/%s/%s", scheme, s.Val.Endpoint, s.Val.BucketName, objectKey)
}

// SafeContentType sniffs the type from the file head instead of trusting the client,
// and downgrades types a browser would render/execute to a download.
func SafeContentType(head []byte) string {
	ct := http.DetectContentType(head)
	if strings.HasPrefix(ct, "text/html") || strings.HasPrefix(ct, "text/xml") {
		return "application/octet-stream"
	}
	return ct
}

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, " ", "-")
	if name == "" || name == "." || name == "/" {
		return "file"
	}
	return name
}

func randomShortCode(length int) string {
	if length <= 0 {
		length = 8
	}

	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return uuid.NewString()[:length]
	}

	code := strings.TrimRight(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), "=")
	code = strings.ToLower(code)
	if len(code) > length {
		return code[:length]
	}
	for len(code) < length {
		code += "x"
	}
	return code
}
