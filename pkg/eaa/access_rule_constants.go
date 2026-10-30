package eaa

// Access rule setting constants.
const (
	AccessRuleSettingURL                  = "url"
	AccessRuleSettingGroup                = "group"
	AccessRuleSettingUser                 = "user"
	AccessRuleSettingClientIP             = "clientip"
	AccessRuleSettingCountry              = "country"
	AccessRuleSettingTime                 = "time"
	AccessRuleSettingMethod               = "method"
	AccessRuleSettingBrowser              = "browser"
	AccessRuleSettingOS                   = "os"
	AccessRuleSettingDevice               = "device"
	AccessRuleSettingEAAClientAppHost     = "EAAClientAppHost"
	AccessRuleSettingEAAClientAppPort     = "EAAClientAppPort"
	AccessRuleSettingEAAClientAppProtocol = "EAAClientAppProtocol"
	AccessRuleSettingDevicePosture        = "DevicePostureRiskAssessment"
	AccessRuleSettingDeviceRiskTier       = "device_risk_tier"
	AccessRuleSettingDeviceRiskTag        = "device_risk_tag"
)

// Service type integer constants.
const (
	ServiceTypeWAFInt = 1 + iota
	ServiceTypeAccelerationInt
	ServiceTypeAVInt
	ServiceTypeIPSInt
	ServiceTypeSLBInt
	ServiceTypeAccessCtrlInt
	ServiceTypeRewriteInt
)

// Admin state, rule action, operator, and rule status constants.
const (
	AdminStateEnabled = 1
	OperatorIs        = "=="
	OperatorIsNot     = "!="
	RuleOn            = "on"
	RuleOff           = "off"
)
