package modelpreset

import (
	"github.com/flexigpt/inference-go/capabilityoverride"
	"github.com/flexigpt/inference-go/internal/sdkutil"
	"github.com/flexigpt/inference-go/spec"
)

const (
	ProviderMeta spec.ProviderName = "meta"

	DisplayNameProviderMeta = "Meta"
)

const (
	ModelNameMuseWonder10 spec.ModelName = "muse-wonder-1.0"

	ModelNameMuseEmber11 spec.ModelName = "muse-ember-1.1"
	ModelNameMuseEmber10 spec.ModelName = "muse-ember-1.0"

	ModelNameMuseSpark13            spec.ModelName = "muse-spark-1.3"
	ModelNameMuseSpark13Contributor spec.ModelName = "muse-spark-1.3-contributor"
	ModelNameMuseSpark12            spec.ModelName = "muse-spark-1.2"
	ModelNameMuseSpark12Contributor spec.ModelName = "muse-spark-1.2-contributor"
	ModelNameMuseSpark11            spec.ModelName = "muse-spark-1.1"

	ModelNameLlama4BehemothLocal spec.ModelName = "llama4-behemoth"
	ModelNameLlama4MaverickLocal spec.ModelName = "llama4-maverick"
	ModelNameLlama4ScoutLocal    spec.ModelName = "llama4-scout"
)

const (
	DisplayNameMuseWonder10 = "Muse Wonder 1.0"

	DisplayNameMuseEmber11 = "Muse Ember 1.1"
	DisplayNameMuseEmber10 = "Muse Ember 1.0"

	DisplayNameMuseSpark13            = "Muse Spark 1.3"
	DisplayNameMuseSpark13Contributor = "Muse Spark 1.3 Contributor"
	DisplayNameMuseSpark12            = "Muse Spark 1.2"
	DisplayNameMuseSpark12Contributor = "Muse Spark 1.2 Contributor"
	DisplayNameMuseSpark11            = "Muse Spark 1.1"

	DisplayNameLlama4Behemoth = "Llama 4 Behemoth"
	DisplayNameLlama4Maverick = "Llama 4 Maverick"
	DisplayNameLlama4Scout    = "Llama 4 Scout"
)

const (
	PresetMuseWonder10 ModelPresetID = "museWonder10"

	PresetMuseEmber11 ModelPresetID = "museEmber11"
	PresetMuseEmber10 ModelPresetID = "museEmber10"

	PresetMuseSpark13            ModelPresetID = "museSpark13"
	PresetMuseSpark13Contributor ModelPresetID = "museSpark13Contributor"
	PresetMuseSpark12            ModelPresetID = "museSpark12"
	PresetMuseSpark12Contributor ModelPresetID = "museSpark12Contributor"
	PresetMuseSpark11            ModelPresetID = "museSpark11"

	PresetLlama4Behemoth ModelPresetID = "llama4Behemoth"
	PresetLlama4Maverick ModelPresetID = "llama4Maverick"
	PresetLlama4Scout    ModelPresetID = "llama4Scout"
)

var modelMetaMuseWonder10 = ModelPreset{
	ID:          PresetMuseWonder10,
	Name:        ModelNameMuseWonder10,
	DisplayName: DisplayNameMuseWonder10,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseWonder10,
		Stream:          true,
		MaxPromptLength: 1000000,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
		spec.ReasoningLevelMax,
	}),
}

var modelMetaMuseEmber11 = ModelPreset{
	ID:          PresetMuseEmber11,
	Name:        ModelNameMuseEmber11,
	DisplayName: DisplayNameMuseEmber11,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseEmber11,
		Stream:          true,
		MaxPromptLength: 1000000,
		MaxOutputLength: 500000,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
		spec.ReasoningLevelMax,
	}),
}

var modelMetaMuseEmber10 = ModelPreset{
	ID:          PresetMuseEmber10,
	Name:        ModelNameMuseEmber10,
	DisplayName: DisplayNameMuseEmber10,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseEmber10,
		Stream:          true,
		MaxPromptLength: 1000000,
		MaxOutputLength: 500000,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
		spec.ReasoningLevelMax,
	}),
}

var modelMetaMuseSpark13 = ModelPreset{
	ID:          PresetMuseSpark13,
	Name:        ModelNameMuseSpark13,
	DisplayName: DisplayNameMuseSpark13,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseSpark13,
		Stream:          true,
		MaxPromptLength: 1048576,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
		spec.ReasoningLevelMax,
	}),
}

var modelMetaMuseSpark13Contributor = ModelPreset{
	ID:          PresetMuseSpark13Contributor,
	Name:        ModelNameMuseSpark13Contributor,
	DisplayName: DisplayNameMuseSpark13Contributor,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseSpark13Contributor,
		Stream:          true,
		MaxPromptLength: 1048576,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
	}),
}

var modelMetaMuseSpark12 = ModelPreset{
	ID:          PresetMuseSpark12,
	Name:        ModelNameMuseSpark12,
	DisplayName: DisplayNameMuseSpark12,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseSpark12,
		Stream:          true,
		MaxPromptLength: 1048576,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
	}),
}

var modelMetaMuseSpark12Contributor = ModelPreset{
	ID:          PresetMuseSpark12Contributor,
	Name:        ModelNameMuseSpark12Contributor,
	DisplayName: DisplayNameMuseSpark12Contributor,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseSpark12Contributor,
		Stream:          true,
		MaxPromptLength: 1048576,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
	}),
}

var modelMetaMuseSpark11 = ModelPreset{
	ID:          PresetMuseSpark11,
	Name:        ModelNameMuseSpark11,
	DisplayName: DisplayNameMuseSpark11,
	ModelParam: spec.ModelParam{
		Name:            ModelNameMuseSpark11,
		Stream:          true,
		MaxPromptLength: 1048576,
		MaxOutputLength: 131072,
		Temperature:     nil,
		Reasoning:       reasoningSingle(spec.ReasoningLevelHigh),
		SystemPrompt:    "",
		Timeout:         1800,
	},
	CapabilitiesOverride: levelReasoningOverride([]spec.ReasoningLevel{
		spec.ReasoningLevelMinimal,
		spec.ReasoningLevelLow,
		spec.ReasoningLevelMedium,
		spec.ReasoningLevelHigh,
		spec.ReasoningLevelXHigh,
	}),
}

var providerMeta = ProviderPreset{
	Name:                     ProviderMeta,
	DisplayName:              DisplayNameProviderMeta,
	SDKType:                  spec.ProviderSDKTypeOpenAIResponses,
	Origin:                   "https://api.meta.ai",
	ChatCompletionPathPrefix: spec.DefaultOpenAIResponsesPrefix,
	APIKeyHeaderKey:          spec.DefaultAuthorizationHeaderKey,
	DefaultHeaders:           sdkutil.CloneStringMap(spec.DefaultBaseHeaders),
	CapabilitiesOverride: &capabilityoverride.ModelCapabilitiesOverride{
		ModalitiesIn: []spec.Modality{
			spec.ModalityTextIn,
			spec.ModalityImageIn,
			spec.ModalityFileIn,
		},
		ModalitiesOut: []spec.Modality{
			spec.ModalityTextOut,
		},
		ReasoningCapabilities: &capabilityoverride.ReasoningCapabilitiesOverride{
			SupportsReasoningConfig: new(true),
			SupportedReasoningTypes: []spec.ReasoningType{
				spec.ReasoningTypeSingleWithLevels,
			},
			SupportedReasoningLevels: []spec.ReasoningLevel{
				spec.ReasoningLevelMinimal,
				spec.ReasoningLevelLow,
				spec.ReasoningLevelMedium,
				spec.ReasoningLevelHigh,
				spec.ReasoningLevelXHigh,
				spec.ReasoningLevelMax,
			},
			SupportsSummaryStyle:             new(true),
			SupportsReasoningContext:         new(false),
			SupportsReasoningMode:            new(false),
			SupportsEncryptedReasoningInput:  new(true),
			TemperatureDisallowedWhenEnabled: new(false),
		},
		StopSequenceCapabilities: &capabilityoverride.StopSequenceCapabilitiesOverride{
			IsSupported:             new(false),
			DisallowedWithReasoning: new(false),
			MaxSequences:            new(0),
		},
		OutputCapabilities: &capabilityoverride.OutputCapabilitiesOverride{
			SupportedOutputFormats: []spec.OutputFormatKind{
				spec.OutputFormatKindText,
				spec.OutputFormatKindJSONSchema,
			},
			SupportsVerbosity: new(false),
		},
		ToolCapabilities: &capabilityoverride.ToolCapabilitiesOverride{
			SupportedToolTypes: []spec.ToolType{
				spec.ToolTypeFunction,
				spec.ToolTypeWebSearch,
			},
			SupportedToolPolicyModes: []spec.ToolPolicyMode{
				spec.ToolPolicyModeAuto,
			},
			SupportsParallelToolCalls: new(true),
			MaxForcedTools:            new(0),
			SupportedClientToolOutputFormats: []spec.ToolOutputFormatKind{
				spec.ToolOutputFormatKindString,
			},
		},
		CacheCapabilities: &capabilityoverride.CacheCapabilitiesOverride{
			SupportsAutomaticCaching: new(true),
			TopLevel: &capabilityoverride.CacheControlCapabilitiesOverride{
				SupportsTTL: new(true),
				SupportedKinds: []spec.CacheControlKind{
					spec.CacheControlKindEphemeral,
				},
				SupportedTTLs: []spec.CacheControlTTL{
					spec.CacheControlTTLInMemory,
					spec.CacheControlTTL24h,
				},
				SupportsKey: new(true),
			},
		},
	},
	ModelPresets: map[ModelPresetID]ModelPreset{
		PresetMuseWonder10:           modelMetaMuseWonder10,
		PresetMuseEmber11:            modelMetaMuseEmber11,
		PresetMuseEmber10:            modelMetaMuseEmber10,
		PresetMuseSpark13:            modelMetaMuseSpark13,
		PresetMuseSpark13Contributor: modelMetaMuseSpark13Contributor,
		PresetMuseSpark12:            modelMetaMuseSpark12,
		PresetMuseSpark12Contributor: modelMetaMuseSpark12Contributor,
		PresetMuseSpark11:            modelMetaMuseSpark11,
	},
}
