package finanzas

import (
	"errors"
	"testing"
)

// libroConDiciembre devuelve un libro con la alícuota de diciembre ($50) para dos casas.
func libroConDiciembre(t *testing.T) *Libro {
	t.Helper()
	l := NewLibro()
	if err := l.GenerarAlicuotasMensuales([]string{"Casa-10", "Casa-12"}, 2026, 12, 50); err != nil {
		t.Fatalf("generar alícuotas: %v", err)
	}
	return l
}

func TestSaldoSoloRestaPagosAprobados(t *testing.T) {
	l := libroConDiciembre(t)

	id, err := l.ReportarPago("1712345678", "Casa-10", 50, "TRF-1", "comp.pdf")
	if err != nil {
		t.Fatalf("reportar pago: %v", err)
	}
	// Mientras está Pendiente, el pago no descuenta.
	if !l.EstaEnMora("Casa-10") {
		t.Error("con el pago pendiente, Casa-10 debe seguir en mora")
	}

	if err := l.AprobarPago(id); err != nil {
		t.Fatalf("aprobar pago: %v", err)
	}
	saldo, err := l.Saldo("Casa-10")
	if err != nil || saldo != 0 {
		t.Errorf("Casa-10 aprobada: saldo = %.2f, err = %v; se esperaba 0", saldo, err)
	}
	if l.EstaEnMora("Casa-10") {
		t.Error("Casa-10 pagó y fue aprobada: no debe estar en mora")
	}
	if !l.EstaEnMora("Casa-12") {
		t.Error("Casa-12 no pagó: debe estar en mora")
	}
}

func TestPagoRechazadoNoDescuenta(t *testing.T) {
	l := libroConDiciembre(t)
	id, _ := l.ReportarPago("1723456789", "Casa-12", 50, "TRF-2", "comp.pdf")
	if err := l.RechazarPago(id, "no llegó"); err != nil {
		t.Fatalf("rechazar: %v", err)
	}
	if saldo, _ := l.Saldo("Casa-12"); saldo != 50 {
		t.Errorf("pago rechazado: saldo = %.2f, se esperaba 50", saldo)
	}
}

func TestReglasDeFinanzas(t *testing.T) {
	l := libroConDiciembre(t)

	t.Run("no se cobra dos veces el mismo mes", func(t *testing.T) {
		err := l.GenerarAlicuotasMensuales([]string{"Casa-10"}, 2026, 12, 50)
		if !errors.Is(err, ErrAlicuotaDuplicada) {
			t.Errorf("se esperaba ErrAlicuotaDuplicada, llegó %v", err)
		}
	})

	t.Run("monto negativo", func(t *testing.T) {
		if _, err := l.ReportarPago("1712345678", "Casa-10", -20, "TRF", "c.pdf"); err == nil {
			t.Error("se esperaba un error por monto negativo")
		}
	})

	t.Run("un pago no se revisa dos veces", func(t *testing.T) {
		id, _ := l.ReportarPago("1712345678", "Casa-10", 50, "TRF", "c.pdf")
		_ = l.AprobarPago(id)
		if err := l.AprobarPago(id); !errors.Is(err, ErrPagoYaRevisado) {
			t.Errorf("se esperaba ErrPagoYaRevisado, llegó %v", err)
		}
	})

	t.Run("unidad sin alícuotas", func(t *testing.T) {
		if _, err := l.Saldo("Casa-99"); !errors.Is(err, ErrSinMovimientos) {
			t.Errorf("se esperaba ErrSinMovimientos, llegó %v", err)
		}
	})
}
