// Code generated automatically. DO NOT EDIT.
// Contract: storage v1, bundle digest sha256:9646886aca3fbddaab247796ed1c8261deb4616e82fa514984d8ff3228fcd98e.
package storagev1

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Details of a delegated access refusal.
type DelegatedAccessDeniedDetails struct {
	Reason DelegatedAccessDenyReason `json:"reason"`
	// Permission keys the delegated access lacks; set with reason
	// missing_permissions.
	MissingPermissions []PermissionKey `json:"missing_permissions,omitzero"`
}

// Why a request made with delegated access was refused.
type DelegatedAccessDenyReason string

const (
	DelegatedAccessDenyReasonKindNotAllowed             DelegatedAccessDenyReason = "kind_not_allowed"
	DelegatedAccessDenyReasonAudienceMismatch           DelegatedAccessDenyReason = "audience_mismatch"
	DelegatedAccessDenyReasonTargetMismatch             DelegatedAccessDenyReason = "target_mismatch"
	DelegatedAccessDenyReasonFeatureNotEntitled         DelegatedAccessDenyReason = "feature_not_entitled"
	DelegatedAccessDenyReasonRouteNotAllowed            DelegatedAccessDenyReason = "route_not_allowed"
	DelegatedAccessDenyReasonMissingPermissions         DelegatedAccessDenyReason = "missing_permissions"
	DelegatedAccessDenyReasonEffectNotAllowed           DelegatedAccessDenyReason = "effect_not_allowed"
	DelegatedAccessDenyReasonOutletNotAllowed           DelegatedAccessDenyReason = "outlet_not_allowed"
	DelegatedAccessDenyReasonOrganizationMismatch       DelegatedAccessDenyReason = "organization_mismatch"
	DelegatedAccessDenyReasonFilterNotAllowed           DelegatedAccessDenyReason = "filter_not_allowed"
	DelegatedAccessDenyReasonExpansionNotAllowed        DelegatedAccessDenyReason = "expansion_not_allowed"
	DelegatedAccessDenyReasonImpersonationNotAllowed    DelegatedAccessDenyReason = "impersonation_not_allowed"
	DelegatedAccessDenyReasonCredentialLocation         DelegatedAccessDenyReason = "credential_location"
	DelegatedAccessDenyReasonPrincipalInactive          DelegatedAccessDenyReason = "principal_inactive"
	DelegatedAccessDenyReasonOrganizationKeyNotAdmitted DelegatedAccessDenyReason = "organization_key_not_admitted"
)

// Values returns the valid DelegatedAccessDenyReason values.
func (DelegatedAccessDenyReason) Values() []string {
	return []string{
		string(DelegatedAccessDenyReasonKindNotAllowed),
		string(DelegatedAccessDenyReasonAudienceMismatch),
		string(DelegatedAccessDenyReasonTargetMismatch),
		string(DelegatedAccessDenyReasonFeatureNotEntitled),
		string(DelegatedAccessDenyReasonRouteNotAllowed),
		string(DelegatedAccessDenyReasonMissingPermissions),
		string(DelegatedAccessDenyReasonEffectNotAllowed),
		string(DelegatedAccessDenyReasonOutletNotAllowed),
		string(DelegatedAccessDenyReasonOrganizationMismatch),
		string(DelegatedAccessDenyReasonFilterNotAllowed),
		string(DelegatedAccessDenyReasonExpansionNotAllowed),
		string(DelegatedAccessDenyReasonImpersonationNotAllowed),
		string(DelegatedAccessDenyReasonCredentialLocation),
		string(DelegatedAccessDenyReasonPrincipalInactive),
		string(DelegatedAccessDenyReasonOrganizationKeyNotAdmitted),
	}
}

// Validate reports whether e is a defined DelegatedAccessDenyReason value.
func (e DelegatedAccessDenyReason) Validate() error {
	switch e {
	case DelegatedAccessDenyReasonKindNotAllowed, DelegatedAccessDenyReasonAudienceMismatch, DelegatedAccessDenyReasonTargetMismatch, DelegatedAccessDenyReasonFeatureNotEntitled, DelegatedAccessDenyReasonRouteNotAllowed, DelegatedAccessDenyReasonMissingPermissions, DelegatedAccessDenyReasonEffectNotAllowed, DelegatedAccessDenyReasonOutletNotAllowed, DelegatedAccessDenyReasonOrganizationMismatch, DelegatedAccessDenyReasonFilterNotAllowed, DelegatedAccessDenyReasonExpansionNotAllowed, DelegatedAccessDenyReasonImpersonationNotAllowed, DelegatedAccessDenyReasonCredentialLocation, DelegatedAccessDenyReasonPrincipalInactive, DelegatedAccessDenyReasonOrganizationKeyNotAdmitted:
		return nil
	default:
		return errors.New("invalid DelegatedAccessDenyReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e DelegatedAccessDenyReason) String() string {
	return string(e)
}

// Key identifies a cataloged service permission
// ("<service>.<resource>.<action>").
type PermissionKey string

// Details of the DELEGATED_ACCESS_INACTIVE error.
type DelegatedAccessInactiveDetails struct {
	Reason DelegatedAccessInactiveReason `json:"reason"`
}

// Why a delegated access credential is no longer active.
type DelegatedAccessInactiveReason string

const (
	DelegatedAccessInactiveReasonExpired DelegatedAccessInactiveReason = "expired"
	DelegatedAccessInactiveReasonIdle    DelegatedAccessInactiveReason = "idle"
	DelegatedAccessInactiveReasonRevoked DelegatedAccessInactiveReason = "revoked"
)

// Values returns the valid DelegatedAccessInactiveReason values.
func (DelegatedAccessInactiveReason) Values() []string {
	return []string{
		string(DelegatedAccessInactiveReasonExpired),
		string(DelegatedAccessInactiveReasonIdle),
		string(DelegatedAccessInactiveReasonRevoked),
	}
}

// Validate reports whether e is a defined DelegatedAccessInactiveReason value.
func (e DelegatedAccessInactiveReason) Validate() error {
	switch e {
	case DelegatedAccessInactiveReasonExpired, DelegatedAccessInactiveReasonIdle, DelegatedAccessInactiveReasonRevoked:
		return nil
	default:
		return errors.New("invalid DelegatedAccessInactiveReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e DelegatedAccessInactiveReason) String() string {
	return string(e)
}

// Details of the DELEGATED_ACCESS_UNSUPPORTED error: the client supports too old a
// delegated access version.
type DelegatedAccessUnsupportedDetails struct {
	ContractVersion int `json:"contract_version"`
}

// Details of the CLIENT_UPGRADE_REQUIRED error: the client version is too old.
type ClientUpgradeRequiredDetails struct {
	Client         string `json:"client"`          // Product name from the user agent, for example "gatherdeal-cli".
	MinVersion     string `json:"min_version"`     // Minimum accepted version (SemVer).
	CurrentVersion string `json:"current_version"` // Version the request presented.
}

// The API rate limit that refused the request. The refused request changed
// nothing: wait for retry_after_ms, then send it again. A RATE_LIMITED response
// from any other limit has no details.
type RateLimitedDetails struct {
	Budget RateLimitBudget `json:"budget,omitzero"` // The limit that was exceeded.
	Class  RateClass       `json:"class,omitzero"`  // The class of the refused operation.
	// What the refused request costs, in the same unit as limit: points for the
	// sold budget, 1 request for the web budget.
	Cost int `json:"cost,omitzero"`
	// The most that can be used per minute: points for the sold budget,
	// requests for the web budget.
	Limit int64 `json:"limit,omitzero"`
}

// The per-minute limit a request counts against. sold: your organization's API
// allowance (your own if you have no organization), counted in points. web:
// your use of the GatherDeal web apps, counted as one per request.
type RateLimitBudget string

const (
	RateLimitBudgetSold RateLimitBudget = "sold"
	RateLimitBudgetWeb  RateLimitBudget = "web"
)

// Values returns the valid RateLimitBudget values.
func (RateLimitBudget) Values() []string {
	return []string{
		string(RateLimitBudgetSold),
		string(RateLimitBudgetWeb),
	}
}

// Validate reports whether e is a defined RateLimitBudget value.
func (e RateLimitBudget) Validate() error {
	switch e {
	case RateLimitBudgetSold, RateLimitBudgetWeb:
		return nil
	default:
		return errors.New("invalid RateLimitBudget: " + string(e))
	}
}

// String returns e as a plain string.
func (e RateLimitBudget) String() string {
	return string(e)
}

// What one request to an operation costs against the per-minute API rate limit,
// in points: read 1, write 5, send 5, heavy 10, batch 20. Each operation shows
// its class and points in x-gd-rate. When a request is refused with
// RATE_LIMITED, wait for retry_after_ms before retrying.
type RateClass string

const (
	RateClassRead  RateClass = "read"
	RateClassWrite RateClass = "write"
	RateClassSend  RateClass = "send"
	RateClassHeavy RateClass = "heavy"
	RateClassBatch RateClass = "batch"
)

// Values returns the valid RateClass values.
func (RateClass) Values() []string {
	return []string{
		string(RateClassRead),
		string(RateClassWrite),
		string(RateClassSend),
		string(RateClassHeavy),
		string(RateClassBatch),
	}
}

// Validate reports whether e is a defined RateClass value.
func (e RateClass) Validate() error {
	switch e {
	case RateClassRead, RateClassWrite, RateClassSend, RateClassHeavy, RateClassBatch:
		return nil
	default:
		return errors.New("invalid RateClass: " + string(e))
	}
}

// String returns e as a plain string.
func (e RateClass) String() string {
	return string(e)
}

// List of 1 to 100 public files to read, with optional rendition and display
// preferences for each file.
type ReadPublicFilesInput struct {
	Items []FileReadItem `json:"items"` // From 1 to 100 items.
}

type FileReadItem struct {
	FileID      string          `json:"file_id"`              // FileID is the file to read.
	Selector    MediaSelector   `json:"selector,omitzero"`    // Selector names a rendition; without it the original is read.
	Disposition ReadDisposition `json:"disposition,omitzero"` // Disposition asks how the URL is to be treated; inline when missing.
}

// Format to request for converted audio.
type AudioSelector struct {
	Kind   MediaKind   `json:"kind"`   // Kind is pinned to "audio" when encoded.
	Format AudioFormat `json:"format"` // Format is the encoding of the converted audio.
}

// Identifies which fields apply to the media details or rendition request.
type MediaKind string

const (
	MediaKindImage MediaKind = "image"
	MediaKindAudio MediaKind = "audio"
	MediaKindVideo MediaKind = "video"
	MediaKindFile  MediaKind = "file"
)

// Values returns the valid MediaKind values.
func (MediaKind) Values() []string {
	return []string{
		string(MediaKindImage),
		string(MediaKindAudio),
		string(MediaKindVideo),
		string(MediaKindFile),
	}
}

// Validate reports whether e is a defined MediaKind value.
func (e MediaKind) Validate() error {
	switch e {
	case MediaKindImage, MediaKindAudio, MediaKindVideo, MediaKindFile:
		return nil
	default:
		return errors.New("invalid MediaKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e MediaKind) String() string {
	return string(e)
}

// Encoding of the converted audio.
type AudioFormat string

const (
	AudioFormatAac AudioFormat = "aac"
)

// Values returns the valid AudioFormat values.
func (AudioFormat) Values() []string {
	return []string{
		string(AudioFormatAac),
	}
}

// Validate reports whether e is a defined AudioFormat value.
func (e AudioFormat) Validate() error {
	switch e {
	case AudioFormatAac:
		return nil
	default:
		return errors.New("invalid AudioFormat: " + string(e))
	}
}

// String returns e as a plain string.
func (e AudioFormat) String() string {
	return string(e)
}

// Size and format to request for a resized image.
type ImageSelector struct {
	Kind   MediaKind   `json:"kind"`   // Kind is pinned to "image" when encoded.
	Size   ImageSize   `json:"size"`   // Size bounds the long edge of the image.
	Format ImageFormat `json:"format"` // Format is the encoding of the resized image.
}

// Maximum length of the longer edge in pixels: nano 32, mini 96, small 256,
// medium 640, large 1280, xlarge 1920. Use orig for the original dimensions.
// Images are never enlarged.
type ImageSize string

const (
	ImageSizeNano   ImageSize = "nano"
	ImageSizeMini   ImageSize = "mini"
	ImageSizeSmall  ImageSize = "small"
	ImageSizeMedium ImageSize = "medium"
	ImageSizeLarge  ImageSize = "large"
	ImageSizeXlarge ImageSize = "xlarge"
	ImageSizeOrig   ImageSize = "orig"
)

// Values returns the valid ImageSize values.
func (ImageSize) Values() []string {
	return []string{
		string(ImageSizeNano),
		string(ImageSizeMini),
		string(ImageSizeSmall),
		string(ImageSizeMedium),
		string(ImageSizeLarge),
		string(ImageSizeXlarge),
		string(ImageSizeOrig),
	}
}

// Validate reports whether e is a defined ImageSize value.
func (e ImageSize) Validate() error {
	switch e {
	case ImageSizeNano, ImageSizeMini, ImageSizeSmall, ImageSizeMedium, ImageSizeLarge, ImageSizeXlarge, ImageSizeOrig:
		return nil
	default:
		return errors.New("invalid ImageSize: " + string(e))
	}
}

// String returns e as a plain string.
func (e ImageSize) String() string {
	return string(e)
}

// Encoding of the resized image.
type ImageFormat string

const (
	ImageFormatWebp ImageFormat = "webp"
	ImageFormatJpeg ImageFormat = "jpeg"
)

// Values returns the valid ImageFormat values.
func (ImageFormat) Values() []string {
	return []string{
		string(ImageFormatWebp),
		string(ImageFormatJpeg),
	}
}

// Validate reports whether e is a defined ImageFormat value.
func (e ImageFormat) Validate() error {
	switch e {
	case ImageFormatWebp, ImageFormatJpeg:
		return nil
	default:
		return errors.New("invalid ImageFormat: " + string(e))
	}
}

// String returns e as a plain string.
func (e ImageFormat) String() string {
	return string(e)
}

// How to handle the file at the URL: display it inline or download it.
// Unchecked file types and types that cannot be displayed safely always
// require a download.
type ReadDisposition string

const (
	ReadDispositionInline     ReadDisposition = "inline"
	ReadDispositionAttachment ReadDisposition = "attachment"
)

// Values returns the valid ReadDisposition values.
func (ReadDisposition) Values() []string {
	return []string{
		string(ReadDispositionInline),
		string(ReadDispositionAttachment),
	}
}

// Validate reports whether e is a defined ReadDisposition value.
func (e ReadDisposition) Validate() error {
	switch e {
	case ReadDispositionInline, ReadDispositionAttachment:
		return nil
	default:
		return errors.New("invalid ReadDisposition: " + string(e))
	}
}

// String returns e as a plain string.
func (e ReadDisposition) String() string {
	return string(e)
}

type ReadFilesOutput struct {
	// One item per input item, in request order. Not-found covers every file
	// the caller may not read.
	Results ItemResultsFileRead `json:"results"`
}

// Outcome of every item of a batch in which each item succeeds or fails on its
// own.
type ItemResultsFileRead struct {
	Items []ItemResultFileRead `json:"items"`
}

// Outcome of one item of a batch in which each item succeeds or fails on its
// own: data when it succeeded, problem when it failed.
type ItemResultFileRead struct {
	Index   int                `json:"index"`            // Position of the item in the request, from 0.
	OK      bool               `json:"ok"`               // Whether the item succeeded.
	Data    *FileRead          `json:"data,omitzero"`    // Result of a successful item.
	Problem *ItemResultProblem `json:"problem,omitzero"` // Why a failed item failed.
}

type FileRead struct {
	FileID     string     `json:"file_id"`     // FileID is the file of the item.
	MimeType   string     `json:"mime_type"`   // MimeType is the media type of the file.
	SizeBytes  int64      `json:"size_bytes"`  // SizeBytes is the size of the file.
	Media      MediaInfo  `json:"media"`       // Media describes what the file holds.
	FileStatus FileStatus `json:"file_status"` // FileStatus is the state of the file's bytes.
	IsScanned  bool       `json:"is_scanned"`  // IsScanned says the scan has finished or given up.
	// DetectedKind is the kind the scan found in the bytes; absent until a scan
	// is done, and when only the state of an upload is told.
	DetectedKind FileKind `json:"detected_kind,omitzero"`
	// DetectedMimeType is the media type the scan found in the bytes; absent as
	// detected_kind is.
	DetectedMimeType string `json:"detected_mime_type,omitzero"`
	// URL is opaque: do not parse or build it. It is sent together with
	// expires_at or not at all.
	URL       string        `json:"url,omitzero"`
	ExpiresAt *time.Time    `json:"expires_at,omitzero"` // ExpiresAt is when url stops working.
	Requested MediaSelector `json:"requested,omitzero"`  // Requested is the selector of the item.
	// Resolved is the rendition that url serves; without it url serves the
	// original.
	Resolved MediaSelector `json:"resolved,omitzero"`
	// DerivativeStatus is absent without a selector, and when the state could
	// not be read in time.
	DerivativeStatus DerivativeStatus `json:"derivative_status,omitzero"`
	RetryAfterMs     *int             `json:"retry_after_ms,omitzero"` // RetryAfterMs is how long to wait before asking again for the rendition.
}

// Duration and loudness waveform of the audio, when available.
type AudioInfo struct {
	Kind       MediaKind `json:"kind"`                 // Kind is pinned to "audio" when encoded.
	DurationMs *int      `json:"duration_ms,omitzero"` // DurationMs is the playing time in milliseconds, absent until known.
	Waveform   []int     `json:"waveform,omitzero"`    // Waveform is 100 loudness values from 0 to 255, over equal windows.
}

// Details for a file other than an image, audio or video.
type GenericFileInfo struct {
	Kind MediaKind `json:"kind"` // Kind is pinned to "file" when encoded.
}

// Dimensions of the image as displayed, when known.
type ImageInfo struct {
	Kind   MediaKind `json:"kind"`            // Kind is pinned to "image" when encoded.
	Width  *int      `json:"width,omitzero"`  // Width is in pixels, absent until known.
	Height *int      `json:"height,omitzero"` // Height is in pixels, absent until known.
}

// Dimensions and duration of the video, when known.
type VideoInfo struct {
	Kind       MediaKind `json:"kind"`                 // Kind is pinned to "video" when encoded.
	Width      *int      `json:"width,omitzero"`       // Width is in pixels, absent until known.
	Height     *int      `json:"height,omitzero"`      // Height is in pixels, absent until known.
	DurationMs *int      `json:"duration_ms,omitzero"` // DurationMs is the playing time in milliseconds, absent until known.
}

// State of the file's contents. An unavailable file is missing from storage.
type FileStatus string

const (
	FileStatusAwaitingUpload FileStatus = "awaiting_upload"
	FileStatusProcessing     FileStatus = "processing"
	FileStatusReady          FileStatus = "ready"
	FileStatusUnavailable    FileStatus = "unavailable"
)

// Values returns the valid FileStatus values.
func (FileStatus) Values() []string {
	return []string{
		string(FileStatusAwaitingUpload),
		string(FileStatusProcessing),
		string(FileStatusReady),
		string(FileStatusUnavailable),
	}
}

// String returns e as a plain string.
func (e FileStatus) String() string {
	return string(e)
}

// Content category of the original file or one of its variants.
type FileKind string

const (
	FileKindUnknown  FileKind = "unknown"
	FileKindImage    FileKind = "image"
	FileKindVideo    FileKind = "video"
	FileKindAudio    FileKind = "audio"
	FileKindDocument FileKind = "document"
	FileKindArchive  FileKind = "archive"
	FileKindOther    FileKind = "other"
)

// Values returns the valid FileKind values.
func (FileKind) Values() []string {
	return []string{
		string(FileKindUnknown),
		string(FileKindImage),
		string(FileKindVideo),
		string(FileKindAudio),
		string(FileKindDocument),
		string(FileKindArchive),
		string(FileKindOther),
	}
}

// Validate reports whether e is a defined FileKind value.
func (e FileKind) Validate() error {
	switch e {
	case FileKindUnknown, FileKindImage, FileKindVideo, FileKindAudio, FileKindDocument, FileKindArchive, FileKindOther:
		return nil
	default:
		return errors.New("invalid FileKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e FileKind) String() string {
	return string(e)
}

// Status of the requested rendition. If ready, the URL serves the rendition.
// If processing, retry after retry_after_ms milliseconds. If failed, do not
// retry. If ineligible and a URL is present, display the original at that URL;
// no other size is generated for this file. If omitted, the status could not
// be retrieved in time.
type DerivativeStatus string

const (
	DerivativeStatusReady      DerivativeStatus = "ready"
	DerivativeStatusProcessing DerivativeStatus = "processing"
	DerivativeStatusFailed     DerivativeStatus = "failed"
	DerivativeStatusIneligible DerivativeStatus = "ineligible"
)

// Values returns the valid DerivativeStatus values.
func (DerivativeStatus) Values() []string {
	return []string{
		string(DerivativeStatusReady),
		string(DerivativeStatusProcessing),
		string(DerivativeStatusFailed),
		string(DerivativeStatusIneligible),
	}
}

// String returns e as a plain string.
func (e DerivativeStatus) String() string {
	return string(e)
}

// Why one item of a batch failed. The text is always English.
type ItemResultProblem struct {
	Type         string                `json:"type"`                    // URI that identifies the kind of problem.
	Title        string                `json:"title"`                   // Short summary of the kind of problem.
	Status       int                   `json:"status"`                  // HTTP status that the problem corresponds to.
	Detail       string                `json:"detail,omitzero"`         // Explanation of this occurrence.
	Code         string                `json:"code"`                    // Stable error code.
	Retryable    bool                  `json:"retryable"`               // Whether the same item may succeed if sent again.
	RetryAfterMS int64                 `json:"retry_after_ms,omitzero"` // Milliseconds to wait before sending the item again.
	Details      json.RawMessage       `json:"details,omitzero"`        // More data about the problem, shaped by its code.
	Errors       []ItemResultViolation `json:"errors,omitzero"`         // Invalid values of the item.
}

// One invalid value in a failed item, identified by pointer (relative to the
// item, "#" is the item itself) or by parameter.
type ItemResultViolation struct {
	Pointer   string                     `json:"pointer,omitzero"`   // JSON pointer to the value within the item.
	Parameter *ItemResultParameter       `json:"parameter,omitzero"` // Request parameter that holds the value.
	Rule      Rule                       `json:"rule"`               // Validation rule that was broken.
	Params    *ItemResultViolationParams `json:"params,omitzero"`    // Values of the rule.
	Detail    string                     `json:"detail"`             // Explanation of the violation.
}

// The query, path or header parameter that a violation is about.
type ItemResultParameter struct {
	In   ParamIn `json:"in"`   // Part of the request that holds the parameter.
	Name string  `json:"name"` // Name of the parameter.
}

// ParamIn is the location of a request parameter.
type ParamIn string

const (
	ParamInQuery  ParamIn = "query"
	ParamInPath   ParamIn = "path"
	ParamInHeader ParamIn = "header"
)

// Values returns the valid ParamIn values.
func (ParamIn) Values() []string {
	return []string{
		string(ParamInQuery),
		string(ParamInPath),
		string(ParamInHeader),
	}
}

// Rule is the closed set of violation rules.
type Rule string

const (
	RuleRequired             Rule = "required"
	RuleType                 Rule = "type"
	RuleFormat               Rule = "format"
	RuleMin                  Rule = "min"
	RuleMax                  Rule = "max"
	RuleMinLength            Rule = "min_length"
	RuleMaxLength            Rule = "max_length"
	RuleMinItems             Rule = "min_items"
	RuleMaxItems             Rule = "max_items"
	RuleEnum                 Rule = "enum"
	RulePattern              Rule = "pattern"
	RuleUnique               Rule = "unique"
	RuleUnknownField         Rule = "unknown_field"
	RuleInvalid              Rule = "invalid"
	RuleNonCanonicalLanguage Rule = "non_canonical_language"
	RuleDuplicateLanguage    Rule = "duplicate_language"
	RuleNullValue            Rule = "null_value"
	RuleBlankValue           Rule = "blank_value"
	RuleNullMap              Rule = "null_map"
)

// Values returns the valid Rule values.
func (Rule) Values() []string {
	return []string{
		string(RuleRequired),
		string(RuleType),
		string(RuleFormat),
		string(RuleMin),
		string(RuleMax),
		string(RuleMinLength),
		string(RuleMaxLength),
		string(RuleMinItems),
		string(RuleMaxItems),
		string(RuleEnum),
		string(RulePattern),
		string(RuleUnique),
		string(RuleUnknownField),
		string(RuleInvalid),
		string(RuleNonCanonicalLanguage),
		string(RuleDuplicateLanguage),
		string(RuleNullValue),
		string(RuleBlankValue),
		string(RuleNullMap),
	}
}

// Values of the validation rule that was broken, such as its limits or the
// allowed values.
type ItemResultViolationParams struct {
	Min       *float64 `json:"min,omitzero"`        // Smallest allowed value.
	Max       *float64 `json:"max,omitzero"`        // Largest allowed value.
	MinDate   string   `json:"min_date,omitzero"`   // Earliest allowed date.
	MaxDate   string   `json:"max_date,omitzero"`   // Latest allowed date.
	MinLength *int     `json:"min_length,omitzero"` // Smallest allowed length.
	MaxLength *int     `json:"max_length,omitzero"` // Largest allowed length.
	Allowed   []string `json:"allowed,omitzero"`    // Allowed values.
	Format    string   `json:"format,omitzero"`     // Required format.
}

// Details of the QUOTA_EXCEEDED error.
type QuotaExceededDetails struct {
	Quota     string `json:"quota"`     // Quota code, as the owning service declares it (for example "contacts").
	Limit     int64  `json:"limit"`     // The organization's limit.
	Used      int64  `json:"used"`      // Usage before this request.
	Requested int64  `json:"requested"` // Amount this request would have added.
}

type CreateFileUploadInput struct {
	Filename string `json:"filename"`  // Filename is the name a download of the file is offered under.
	Size     int64  `json:"size"`      // Size is the exact number of bytes, 1 B to 200 MiB.
	MimeType string `json:"mime_type"` // MimeType is the declared type; storage records the detected one.
}

type CreateFileUploadOutput struct {
	FileID string            `json:"file_id"`         // FileID names the file in every later operation.
	Upload *FileUploadTarget `json:"upload,omitzero"` // Upload is missing once the bytes have arrived.
}

// Send the file contents to this URL in a single request without your API
// credential.
type FileUploadTarget struct {
	Method    string            `json:"method"`     // Method is the HTTP method of the request.
	URL       string            `json:"url"`        // URL is opaque: do not parse or build it.
	Headers   map[string]string `json:"headers"`    // Headers are sent unchanged; Host and Content-Length are the client's own.
	ExpiresAt time.Time         `json:"expires_at"` // ExpiresAt is when url stops working.
}

// MediaSelector is the "kind"-discriminated union (audio|image). Set exactly one member.
type MediaSelector struct {
	Audio   *AudioSelector        // "audio"
	Image   *ImageSelector        // "image"
	Unknown *UnknownMediaSelector // Only the wire discriminator is retained.
}

type UnknownMediaSelector struct {
	Kind string `json:"kind"`
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u MediaSelector) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Audio != nil {
		set++
	}
	if u.Image != nil {
		set++
	}
	if u.Unknown != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("MediaSelector: set exactly one member")
	}
	if u.Unknown != nil {
		return json.Marshal(u.Unknown)
	}
	if u.Audio != nil {
		m := *u.Audio
		m.Kind = "audio"
		return json.Marshal(m)
	}
	m := *u.Image
	m.Kind = "image"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *MediaSelector) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("MediaSelector: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("MediaSelector: kind must be a string")
	}
	*u = MediaSelector{}
	switch kind {
	case "audio":
		if v, ok := object["format"]; !ok || string(v) == "null" {
			return errors.New("MediaSelector: audio: format is required")
		}
		u.Audio = new(AudioSelector)
		if err := json.Unmarshal(data, u.Audio); err != nil {
			return fmt.Errorf("MediaSelector: audio: %w", err)
		}
	case "image":
		if v, ok := object["size"]; !ok || string(v) == "null" {
			return errors.New("MediaSelector: image: size is required")
		}
		if v, ok := object["format"]; !ok || string(v) == "null" {
			return errors.New("MediaSelector: image: format is required")
		}
		u.Image = new(ImageSelector)
		if err := json.Unmarshal(data, u.Image); err != nil {
			return fmt.Errorf("MediaSelector: image: %w", err)
		}
	default:
		if kind != "" {
			u.Unknown = &UnknownMediaSelector{Kind: kind}
			return nil
		}
		return fmt.Errorf("MediaSelector: unknown kind %q", kind)
	}
	return nil
}

// MediaInfo is the "kind"-discriminated union (audio|file|image|video). Set exactly one member.
type MediaInfo struct {
	Audio   *AudioInfo        // "audio"
	File    *GenericFileInfo  // "file"
	Image   *ImageInfo        // "image"
	Video   *VideoInfo        // "video"
	Unknown *UnknownMediaInfo // Only the wire discriminator is retained.
}

type UnknownMediaInfo struct {
	Kind string `json:"kind"`
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u MediaInfo) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Audio != nil {
		set++
	}
	if u.File != nil {
		set++
	}
	if u.Image != nil {
		set++
	}
	if u.Video != nil {
		set++
	}
	if u.Unknown != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("MediaInfo: set exactly one member")
	}
	if u.Unknown != nil {
		return json.Marshal(u.Unknown)
	}
	if u.Audio != nil {
		m := *u.Audio
		m.Kind = "audio"
		return json.Marshal(m)
	}
	if u.File != nil {
		m := *u.File
		m.Kind = "file"
		return json.Marshal(m)
	}
	if u.Image != nil {
		m := *u.Image
		m.Kind = "image"
		return json.Marshal(m)
	}
	m := *u.Video
	m.Kind = "video"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *MediaInfo) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("MediaInfo: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("MediaInfo: kind must be a string")
	}
	*u = MediaInfo{}
	switch kind {
	case "audio":
		u.Audio = new(AudioInfo)
		if err := json.Unmarshal(data, u.Audio); err != nil {
			return fmt.Errorf("MediaInfo: audio: %w", err)
		}
	case "file":
		u.File = new(GenericFileInfo)
		if err := json.Unmarshal(data, u.File); err != nil {
			return fmt.Errorf("MediaInfo: file: %w", err)
		}
	case "image":
		u.Image = new(ImageInfo)
		if err := json.Unmarshal(data, u.Image); err != nil {
			return fmt.Errorf("MediaInfo: image: %w", err)
		}
	case "video":
		u.Video = new(VideoInfo)
		if err := json.Unmarshal(data, u.Video); err != nil {
			return fmt.Errorf("MediaInfo: video: %w", err)
		}
	default:
		if kind != "" {
			u.Unknown = &UnknownMediaInfo{Kind: kind}
			return nil
		}
		return fmt.Errorf("MediaInfo: unknown kind %q", kind)
	}
	return nil
}
