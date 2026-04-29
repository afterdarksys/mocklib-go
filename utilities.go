package mocklib

import (
	"encoding/json"
)

// UtilitiesClient handles utility operations
type UtilitiesClient struct {
	client *Client
}

// Binary/Hex Conversion

func (u *UtilitiesClient) Bin2Hex(binary string) (string, error) {
	respData, err := u.client.Post("/utilities/bin2hex", map[string]interface{}{"binary": binary})
	if err != nil {
		return "", err
	}
	var result struct {
		Hex string `json:"hex"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Hex, nil
}

func (u *UtilitiesClient) Hex2Bin(hexString string) (string, error) {
	respData, err := u.client.Post("/utilities/hex2bin", map[string]interface{}{"hex": hexString})
	if err != nil {
		return "", err
	}
	var result struct {
		Binary string `json:"binary"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Binary, nil
}

// IP Address Conversion

func (u *UtilitiesClient) IP2Bin(ip string) (string, error) {
	respData, err := u.client.Post("/utilities/ip2bin", map[string]interface{}{"ip": ip})
	if err != nil {
		return "", err
	}
	var result struct {
		Binary string `json:"binary"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Binary, nil
}

func (u *UtilitiesClient) Bin2IP(binary string) (string, error) {
	respData, err := u.client.Post("/utilities/bin2ip", map[string]interface{}{"binary": binary})
	if err != nil {
		return "", err
	}
	var result struct {
		IP string `json:"ip"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.IP, nil
}

func (u *UtilitiesClient) IP2Long(ip string) (int64, error) {
	respData, err := u.client.Post("/utilities/ip2long", map[string]interface{}{"ip": ip})
	if err != nil {
		return 0, err
	}
	var result struct {
		Long int64 `json:"long"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return 0, err
	}
	return result.Long, nil
}

func (u *UtilitiesClient) Long2IP(longInt int64) (string, error) {
	respData, err := u.client.Post("/utilities/long2ip", map[string]interface{}{"long": longInt})
	if err != nil {
		return "", err
	}
	var result struct {
		IP string `json:"ip"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.IP, nil
}

// IPv6 Helpers

func (u *UtilitiesClient) ExpandIPv6(ipv6 string) (string, error) {
	respData, err := u.client.Post("/utilities/expand-ipv6", map[string]interface{}{"ipv6": ipv6})
	if err != nil {
		return "", err
	}
	var result struct {
		Expanded string `json:"expanded"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Expanded, nil
}

func (u *UtilitiesClient) CompressIPv6(ipv6 string) (string, error) {
	respData, err := u.client.Post("/utilities/compress-ipv6", map[string]interface{}{"ipv6": ipv6})
	if err != nil {
		return "", err
	}
	var result struct {
		Compressed string `json:"compressed"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Compressed, nil
}

func (u *UtilitiesClient) IsValidIPv6(ipv6 string) (bool, error) {
	respData, err := u.client.Post("/utilities/validate-ipv6", map[string]interface{}{"ipv6": ipv6})
	if err != nil {
		return false, err
	}
	var result struct {
		Valid bool `json:"valid"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return false, err
	}
	return result.Valid, nil
}

// CIDR Helpers

func (u *UtilitiesClient) CIDRToRange(cidr string) (map[string]interface{}, error) {
	respData, err := u.client.Post("/utilities/cidr-to-range", map[string]interface{}{"cidr": cidr})
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (u *UtilitiesClient) IPInCIDR(ip, cidr string) (bool, error) {
	respData, err := u.client.Post("/utilities/ip-in-cidr", map[string]interface{}{"ip": ip, "cidr": cidr})
	if err != nil {
		return false, err
	}
	var result struct {
		InRange bool `json:"in_range"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return false, err
	}
	return result.InRange, nil
}

func (u *UtilitiesClient) CIDROverlap(cidr1, cidr2 string) (bool, error) {
	respData, err := u.client.Post("/utilities/cidr-overlap", map[string]interface{}{"cidr1": cidr1, "cidr2": cidr2})
	if err != nil {
		return false, err
	}
	var result struct {
		Overlap bool `json:"overlap"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return false, err
	}
	return result.Overlap, nil
}

// YAML Helpers

func (u *UtilitiesClient) YAMLToJSON(yamlStr string) (map[string]interface{}, error) {
	respData, err := u.client.Post("/utilities/yaml-to-json", map[string]interface{}{"yaml": yamlStr})
	if err != nil {
		return nil, err
	}
	var result struct {
		JSON map[string]interface{} `json:"json"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, err
	}
	return result.JSON, nil
}

func (u *UtilitiesClient) JSONToYAML(jsonObj map[string]interface{}) (string, error) {
	respData, err := u.client.Post("/utilities/json-to-yaml", map[string]interface{}{"json": jsonObj})
	if err != nil {
		return "", err
	}
	var result struct {
		YAML string `json:"yaml"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.YAML, nil
}

// Base64 Helpers

func (u *UtilitiesClient) Base64Encode(data string) (string, error) {
	respData, err := u.client.Post("/utilities/base64-encode", map[string]interface{}{"data": data})
	if err != nil {
		return "", err
	}
	var result struct {
		Encoded string `json:"encoded"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Encoded, nil
}

func (u *UtilitiesClient) Base64Decode(encoded string) (string, error) {
	respData, err := u.client.Post("/utilities/base64-decode", map[string]interface{}{"encoded": encoded})
	if err != nil {
		return "", err
	}
	var result struct {
		Decoded string `json:"decoded"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Decoded, nil
}

// Hash Helpers

func (u *UtilitiesClient) MD5(data string) (string, error) {
	respData, err := u.client.Post("/utilities/md5", map[string]interface{}{"data": data})
	if err != nil {
		return "", err
	}
	var result struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Hash, nil
}

func (u *UtilitiesClient) SHA1(data string) (string, error) {
	respData, err := u.client.Post("/utilities/sha1", map[string]interface{}{"data": data})
	if err != nil {
		return "", err
	}
	var result struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Hash, nil
}

func (u *UtilitiesClient) SHA256(data string) (string, error) {
	respData, err := u.client.Post("/utilities/sha256", map[string]interface{}{"data": data})
	if err != nil {
		return "", err
	}
	var result struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Hash, nil
}

func (u *UtilitiesClient) SHA512(data string) (string, error) {
	respData, err := u.client.Post("/utilities/sha512", map[string]interface{}{"data": data})
	if err != nil {
		return "", err
	}
	var result struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Hash, nil
}

// UUID Helpers

func (u *UtilitiesClient) GenerateUUID(version int) (string, error) {
	respData, err := u.client.Post("/utilities/generate-uuid", map[string]interface{}{"version": version})
	if err != nil {
		return "", err
	}
	var result struct {
		UUID string `json:"uuid"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.UUID, nil
}

func (u *UtilitiesClient) ValidateUUID(uuidStr string) (bool, error) {
	respData, err := u.client.Post("/utilities/validate-uuid", map[string]interface{}{"uuid": uuidStr})
	if err != nil {
		return false, err
	}
	var result struct {
		Valid bool `json:"valid"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return false, err
	}
	return result.Valid, nil
}

// String Helpers

func (u *UtilitiesClient) Slugify(text string) (string, error) {
	respData, err := u.client.Post("/utilities/slugify", map[string]interface{}{"text": text})
	if err != nil {
		return "", err
	}
	var result struct {
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.Slug, nil
}

func (u *UtilitiesClient) RandomString(length int, charset string) (string, error) {
	respData, err := u.client.Post("/utilities/random-string", map[string]interface{}{
		"length":  length,
		"charset": charset,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		String string `json:"string"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.String, nil
}

// ARN Helpers

func (u *UtilitiesClient) ParseARN(arn string) (map[string]string, error) {
	respData, err := u.client.Post("/utilities/parse-arn", map[string]interface{}{"arn": arn})
	if err != nil {
		return nil, err
	}
	var result map[string]string
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (u *UtilitiesClient) BuildARN(service, resource, account, region, partition string) (string, error) {
	respData, err := u.client.Post("/utilities/build-arn", map[string]interface{}{
		"service":   service,
		"resource":  resource,
		"account":   account,
		"region":    region,
		"partition": partition,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		ARN string `json:"arn"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	return result.ARN, nil
}

func (u *UtilitiesClient) ValidateARN(arn string) (bool, error) {
	respData, err := u.client.Post("/utilities/validate-arn", map[string]interface{}{"arn": arn})
	if err != nil {
		return false, err
	}
	var result struct {
		Valid bool `json:"valid"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return false, err
	}
	return result.Valid, nil
}
