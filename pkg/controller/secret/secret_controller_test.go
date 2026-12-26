package secret_test

import (
	"context"
	"os"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/flowcontrol"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/mittwald/kubernetes-secret-generator/pkg/apis"
	"github.com/mittwald/kubernetes-secret-generator/pkg/apis/secretgenerator/v1alpha1"
	"github.com/mittwald/kubernetes-secret-generator/pkg/controller/secret"
)

var mgr manager.Manager

const labelSecretGeneratorTest = "kubernetes-secret-generator-test"

func getSecretName() string {
	return uuid.New().String()
}

func TestMain(m *testing.M) {
	setupViper()

	// add custom resources to scheme
	if err := apis.AddToScheme(scheme.Scheme); err != nil {
		panic(err)
	}

	cfgPath := os.Getenv("KUBECONFIG")
	if cfgPath != "" {
		cfg, err := clientcmd.BuildConfigFromFlags("", cfgPath)
		if err != nil {
			panic(err)
		}

		mgrOpts := manager.Options{
			NewClient: func(config *rest.Config, options client.Options) (client.Client, error) {
				config.RateLimiter = flowcontrol.NewFakeAlwaysRateLimiter()
				options.Cache = nil
				return client.New(config, options)
			},
		}

		mgr, err = manager.New(cfg, mgrOpts)
		if err != nil {
			panic(err)
		}

		if err = apis.AddToScheme(mgr.GetScheme()); err != nil {
			panic(err)
		}

		reset()
	}

	code := m.Run()

	os.Exit(code)
}

func requireCluster(t *testing.T) {
	t.Helper()
	if mgr == nil {
		t.Skip("KUBECONFIG is not set; skipping cluster integration test")
	}
}

func setupViper() {
	viper.Set("secret-length", 40)
	viper.Set("regenerate-insecure", false)
	viper.Set("ssh-key-length", 2048)
}

func reset() {
	list := &corev1.SecretList{}
	err := mgr.GetClient().List(context.TODO(),
		list,
		client.MatchingLabels(map[string]string{
			labelSecretGeneratorTest: "yes",
		}),
	)
	if err != nil {
		panic(err)
	}

	for _, s := range list.Items {
		err = mgr.GetClient().Delete(context.TODO(), &s)
		if err != nil {
			panic(err)
		}
	}

	sshList := &v1alpha1.SSHKeyPairList{}
	err = mgr.GetClient().List(context.TODO(),
		sshList,
		client.MatchingLabels(map[string]string{
			labelSecretGeneratorTest: "yes",
		}),
	)
	if err != nil {
		panic(err)
	}

	for _, s := range sshList.Items {
		err = mgr.GetClient().Delete(context.TODO(), &s)
		if err != nil {
			panic(err)
		}
	}

	stringSecretList := &v1alpha1.StringSecretList{}
	err = mgr.GetClient().List(context.TODO(),
		stringSecretList,
		client.MatchingLabels(map[string]string{
			labelSecretGeneratorTest: "yes",
		}),
	)
	if err != nil {
		panic(err)
	}

	for _, s := range stringSecretList.Items {
		err = mgr.GetClient().Delete(context.TODO(), &s)
		if err != nil {
			panic(err)
		}
	}

	basicAuthList := &v1alpha1.BasicAuthList{}
	err = mgr.GetClient().List(context.TODO(),
		basicAuthList,
		client.MatchingLabels(map[string]string{
			labelSecretGeneratorTest: "yes",
		}),
	)
	if err != nil {
		panic(err)
	}

	for _, s := range basicAuthList.Items {
		err = mgr.GetClient().Delete(context.TODO(), &s)
		if err != nil {
			panic(err)
		}
	}
}

func doReconcile(t *testing.T, targetSecret *corev1.Secret, isErr bool) {
	rec := secret.NewReconciler(mgr)
	req := reconcile.Request{NamespacedName: types.NamespacedName{Name: targetSecret.Name, Namespace: targetSecret.Namespace}}

	res, err := rec.Reconcile(context.TODO(), req)

	if isErr {
		require.Error(t, err)
	} else {
		require.NoError(t, err)
	}
	require.Equal(t, reconcile.Result{}, res)
}

func TestDoesNotTouchOtherSecrets(t *testing.T) {
	requireCluster(t)
	secret := &corev1.Secret{
		Type: corev1.SecretTypeOpaque,
		ObjectMeta: metav1.ObjectMeta{
			Name:      getSecretName(),
			Namespace: "default",
			Labels: map[string]string{
				labelSecretGeneratorTest: "yes",
			},
		},
		Data: map[string][]byte{
			"testkey":  []byte("test"),
			"testkey2": []byte("test2"),
		},
	}

	require.NoError(t, mgr.GetClient().Create(context.TODO(), secret))

	doReconcile(t, secret, false)

	out := &corev1.Secret{}
	require.NoError(t, mgr.GetClient().Get(context.TODO(), types.NamespacedName{
		Name:      secret.Name,
		Namespace: secret.Namespace}, out))

	if !reflect.DeepEqual(secret, out) {
		t.Errorf("secret without operator annotations has been reconciled")
	}
}
