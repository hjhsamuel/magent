package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/hjhsamuel/magent/internal/codex"
	"github.com/hjhsamuel/magent/internal/store/schema"
	"github.com/hjhsamuel/magent/pkg/cryptox"
	"github.com/hjhsamuel/magent/pkg/fx"
	"github.com/hjhsamuel/magent/pkg/token"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *Service) CheckWorkspaceStatus(auth *utils.Auth) (corev1.PodPhase, error) {
	endpoint, err := s.getEndpoint(auth.ID)
	if err != nil {
		return corev1.PodUnknown, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	transport, err := codex.NewWebSocketConnContext(ctx, endpoint, s.getWebsocketHeaders())
	if err != nil {
		//
		ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second*3)
		defer cancel2()

		pod, err := s.k8s.GetPod(ctx2, s.k8s.Namespace(), fmt.Sprintf("codex-%d", auth.ID))
		if err != nil {
			if apierrors.IsNotFound(err) {
				return corev1.PodUnknown, nil
			}
			return corev1.PodUnknown, err
		}
		// pod 状态为 running，需要等待 websocket 连接成功
		if pod.Status.Phase == corev1.PodRunning {
			return corev1.PodPending, nil
		} else {
			return pod.Status.Phase, nil
		}
	}
	_ = transport.Close()

	return corev1.PodRunning, nil
}

func (s *Service) CreateWorkspace(auth *utils.Auth) error {
	status, err := s.CheckWorkspaceStatus(auth)
	if err != nil {
		return err
	}

	switch status {
	case corev1.PodRunning, corev1.PodPending:
		return nil
	case corev1.PodSucceeded, corev1.PodFailed:
		return errors.New("init user workspace error")
	default:
		return s.initUserWorkspace(context.Background(), auth)
	}
}

func (s *Service) initUserWorkspace(parent context.Context, auth *utils.Auth) error {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()

	// 检测 pod 是否存在
	podName := fmt.Sprintf("codex-%d", auth.ID)
	namespace := s.k8s.Namespace()
	_, err := s.k8s.GetPod(ctx, namespace, podName)
	missing := apierrors.IsNotFound(err)
	if err != nil && !missing {
		return err
	}

	if missing {
		userToken, err := token.GenerateJWTWithoutExp(auth.Raw, utils.GetJwtSalt())
		if err != nil {
			return err
		}

		// 创建用户工作目录
		if err = s.createUserWorkspace(auth); err != nil {
			return err
		}

		// 创建pod
		automountToken, hostUsers := false, false
		procMount := corev1.UnmaskedProcMount
		_, err = s.k8s.CreatePod(
			ctx,
			&corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name:      podName,
					Namespace: namespace,
					Labels: map[string]string{
						s.runtimePod.Label.Key: s.runtimePod.Label.Value,
					},
					Annotations: map[string]string{
						fmt.Sprintf("container.apparmor.security.beta.kubernetes.io/%s", podName): "unconfined",
					},
				},
				Spec: corev1.PodSpec{
					Hostname:                     podName,
					Subdomain:                    s.runtimePod.SubDomain,
					AutomountServiceAccountToken: &automountToken,
					// An unmasked proc mount requires a private user namespace.
					HostUsers: &hostUsers,
					NodeSelector: map[string]string{
						s.runtimePod.Label.Key: s.runtimePod.Label.Value,
					},
					Containers: []corev1.Container{{
						Name:  podName,
						Image: s.runtimePod.Image,
						SecurityContext: &corev1.SecurityContext{
							AppArmorProfile: &corev1.AppArmorProfile{
								Type: corev1.AppArmorProfileTypeUnconfined,
							},
							SeccompProfile: &corev1.SeccompProfile{
								Type: corev1.SeccompProfileTypeUnconfined,
							},
							ProcMount: &procMount,
						},
						Command: []string{
							"codex",
							"app-server",
							"--listen",
							"ws://0.0.0.0:8000",
							"--ws-auth",
							"capability-token",
							"--ws-token-sha256",
							"$(TOKEN_SHA256)",
						},
						Env: []corev1.EnvVar{
							{Name: "CODEX_HOME", Value: "/app/.codex"},
							{Name: "TOKEN_SHA256", Value: cryptox.TokenSha256(s.wsToken)},
							{Name: "MAGENT_USER_TOKEN", Value: userToken},
						},
						VolumeMounts: []corev1.VolumeMount{
							{
								Name:      "workspace",
								MountPath: "/etc/codex",
								SubPath:   ConfigDirName,
							},
							{
								Name:      "workspace",
								MountPath: "/app/.codex",
								SubPath:   fmt.Sprintf("%s/%d", UserWorkDirName, auth.ID),
							},
							{
								Name:      "workspace",
								MountPath: "/root/.agents/skills",
								SubPath:   SkillDirName,
								ReadOnly:  true,
							},
							//{
							//	Name:      "workspace",
							//	MountPath: "/root/.codex/agents",
							//	SubPath:   AgentDirName,
							//	ReadOnly:  true,
							//},
						},
					}},
					Volumes: []corev1.Volume{
						{
							Name: "workspace",
							VolumeSource: corev1.VolumeSource{
								PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
									ClaimName: s.runtimePod.Pvc,
								},
							},
						},
					},
				},
			},
		)
		if err != nil && !apierrors.IsAlreadyExists(err) {
			return err
		}
	}

	return nil
}

func (s *Service) createUserWorkspace(auth *utils.Auth) error {
	path, exists := s.isUserWorkspaceExists(auth)
	if exists {
		return nil
	}

	_ = os.MkdirAll(path, os.ModePerm)

	if err := fx.CopyFile(
		filepath.Join(WorkspaceDir, "models.json"),
		filepath.Join(path, "models.json"),
	); err != nil {
		return err
	}

	if err := fx.CopyFile(
		filepath.Join(WorkspaceDir, "config.toml"),
		filepath.Join(path, "config.toml"),
	); err != nil {
		return err
	}

	return nil
}

func (s *Service) updateWorkspaceConfig(tools ...*schema.Tool) error {
	if len(tools) == 0 {
		return nil
	}

	var (
		addMcps = make([]*schema.Tool, 0)
		delMcps = make([]*schema.Tool, 0)
	)
	for _, item := range tools {
		if item.Kind != schema.ToolMcp {
			continue
		}

		switch item.Status {
		case schema.ToolStateReady:
			addMcps = append(addMcps, item)
		case schema.ToolStateUninstall:
			delMcps = append(delMcps, item)
		default:
			continue
		}
	}

	// 更新 config.toml
	if len(addMcps) != 0 || len(delMcps) != 0 {
		cfg, err := s.getWorkspaceConfig(addMcps, delMcps)
		if err != nil {
			return err
		}
		content, err := toml.Marshal(cfg)
		if err != nil {
			return err
		}
		err = os.WriteFile(filepath.Join(WorkspaceDir, ConfigDirName, "config.toml"), content, 0644)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) isUserWorkspaceExists(auth *utils.Auth) (string, bool) {
	path := filepath.Join(WorkspaceDir, UserWorkDirName, strconv.Itoa(auth.ID))
	if _, err := os.Stat(path); err != nil {
		return path, false
	}
	if _, err := os.Stat(filepath.Join(path, "config.toml")); err != nil {
		return path, false
	}
	return path, true
}

func (s *Service) getWorkspaceConfig(addMcps, delMcps []*schema.Tool) (*codex.Config, error) {
	path := filepath.Join(WorkspaceDir, "config.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &codex.Config{
		McpServers: make(map[string]codex.McpServer),
	}
	if err = toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}

	for _, item := range delMcps {
		delete(cfg.McpServers, item.Name)
	}
	for _, item := range addMcps {
		info := codex.McpServer{
			Url:            item.Url,
			HttpHeaders:    make(map[string]string),
			ToolTimeoutSec: 1800,
		}
		if item.Token != "" {
			info.HttpHeaders["Authorization"] = "Bearer " + item.Token
		} else {
			info.BearerTokenEnvVar = "MAGENT_USER_TOKEN"
		}
		cfg.McpServers[item.Name] = info
	}
	return cfg, nil
}

func (s *Service) codexAddress(id int) string {
	return fmt.Sprintf("codex-%d.%s:8000", id, s.runtimePod.SubDomain)
}

func (s *Service) getEndpoint(id int) (string, error) {
	return "ws://" + s.codexAddress(id), nil
}
