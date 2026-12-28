//go:build !windows

package platform

type Injector struct{}

func New() *Injector                             { return &Injector{} }
func (*Injector) Apply([]string, int, int, bool) {}
func (*Injector) SetTarget(uintptr)              {}
func Windows() []string {
	return []string{"Énumération des fenêtres disponible sous Windows uniquement"}
}
func Monitors() []string {
	return []string{"Énumération des écrans disponible sous Windows uniquement"}
}
