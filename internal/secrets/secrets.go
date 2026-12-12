// Package secrets keeps API tokens in the macOS Keychain instead of the database.
package secrets

import "github.com/zalando/go-keyring"

const service = "MemberCatch"

func Set(ref, value string) error    { return keyring.Set(service, ref, value) }
func Get(ref string) (string, error) { return keyring.Get(service, ref) }
func Delete(ref string) error {
	err := keyring.Delete(service, ref)
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}
