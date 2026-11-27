package gitx

import (
	"context"
	"strings"
)

// parseConfigZ 解析 git config --list -z 输出（记录格式 key\nvalue\0）
func parseConfigZ(out string) map[string]string {
	m := map[string]string{}
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		// key 与 value 之间以 \n 分隔
		if i := strings.Index(rec, "\n"); i >= 0 {
			m[rec[:i]] = rec[i+1:]
		} else {
			// 布尔型开关（只有键）
			m[rec] = "true"
		}
	}
	return m
}

// GetConfigMaps 读取三级配置映射
func GetConfigMaps(ctx context.Context, root string) (system, global, local map[string]string) {
	out, err := RunOut(ctx, "", "config", "--system", "--list", "-z")
	if err == nil {
		system = parseConfigZ(out)
	} else {
		system = map[string]string{}
	}
	out, err = RunOut(ctx, "", "config", "--global", "--list", "-z")
	if err == nil {
		global = parseConfigZ(out)
	} else {
		global = map[string]string{}
	}
	local = map[string]string{}
	if root != "" {
		out, err = RunOut(ctx, root, "config", "--local", "--list", "-z")
		if err == nil {
			local = parseConfigZ(out)
		}
	}
	return system, global, local
}

// ConfigSet 写入配置（scope: global | local）
func ConfigSet(ctx context.Context, root, scope, key, value string) error {
	if scope == "global" {
		_, err := RunOut(ctx, "", "config", "--global", key, value)
		return err
	}
	_, err := RunOut(ctx, root, "config", "--local", key, value)
	return err
}

// ConfigUnset 删除配置
func ConfigUnset(ctx context.Context, root, scope, key string) error {
	if scope == "global" {
		_, err := RunOut(ctx, "", "config", "--global", "--unset", key)
		if err != nil && strings.Contains(err.Error(), "multiple values") {
			_, err = RunOut(ctx, "", "config", "--global", "--unset-all", key)
		}
		return err
	}
	_, err := RunOut(ctx, root, "config", "--local", "--unset", key)
	if err != nil && strings.Contains(err.Error(), "multiple values") {
		_, err = RunOut(ctx, root, "config", "--local", "--unset-all", key)
	}
	return err
}

// GetEffectiveValue 读取生效值（就近合并）
func GetEffectiveValue(ctx context.Context, root, key string) string {
	if root != "" {
		if out, err := RunOut(ctx, root, "config", "--get", key); err == nil {
			return strings.TrimSpace(out)
		}
	}
	if out, err := RunOut(ctx, "", "config", "--global", "--get", key); err == nil {
		return strings.TrimSpace(out)
	}
	if out, err := RunOut(ctx, "", "config", "--get", key); err == nil {
		return strings.TrimSpace(out)
	}
	return ""
}
