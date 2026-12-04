package translate

import (
	"context"
	"path/filepath"
	"testing"

	"automate-gform-drive/internal/config"
	"automate-gform-drive/internal/student"
)

type MockProvider struct{}

func (m *MockProvider) Name() string          { return "mock" }
func (m *MockProvider) Model() string         { return "mock-model" }
func (m *MockProvider) PromptVersion() string { return "v1.0" }
func (m *MockProvider) Translate(ctx context.Context, payload *TranslationPayload, glossaryPrompt string) (*TranslationResponse, error) {
	return &TranslationResponse{
		NamaKatakana: "テスト・タロウ",
		Hobi:         "読書",
		TujuanJepang: "スキルアップと貯金のため",
	}, nil
}

func TestGlossaryAndTranslationService(t *testing.T) {
	glossaryPath := filepath.Join("..", "..", "configs", "glossary.yaml")
	g, err := LoadGlossary(glossaryPath)
	if err != nil {
		t.Fatalf("gagal memuat glossary: %v", err)
	}

	val, ok := g.Lookup("Petani")
	if !ok || val != "農業" {
		t.Errorf("Lookup Petani gagal, expected 農業, got %s", val)
	}

	svc, err := NewService(&config.Config{LLMProvider: "gemini"}, glossaryPath)
	if err != nil {
		t.Fatalf("gagal init service: %v", err)
	}

	// Use mock provider
	svc.provider = &MockProvider{}

	cv := &student.CVData{
		NamaRomaji:    "Test Taro",
		TempatLahir:   "Ngawi",
		Hobi:          "Memancing",
		Kelebihan:     "Rajin",
		Kekurangan:    "Pelupa",
		Keahlian:      "Mengelas",
		TujuanJepang:  "Mencari pengalaman",
		RencanaPulang: "Membuka usaha",
		Pendidikan: []student.PendidikanItem{
			{Tingkat: "SMA", Sekolah: "SMK 1", Jurusan: "Teknik Mesin"},
		},
		Pekerjaan: []student.PekerjaanItem{
			{Perusahaan: "PT Maju", Rincian: "Operator Produksi"},
		},
		Keluarga: []student.KeluargaItem{
			{Hubungan: "Ayah", Nama: "Budi", Pekerjaan: "Petani"},
		},
	}

	res, provider, model, ver, err := svc.TranslateCV(context.Background(), cv)
	if err != nil {
		t.Fatalf("TranslateCV failed: %v", err)
	}

	if res.NamaKatakana != "テスト・タロウ" {
		t.Errorf("Expected katakana テスト・タロウ, got %s", res.NamaKatakana)
	}
	if res.TempatLahir != "Ngawi" {
		t.Errorf("Expected TempatLahir original Ngawi, got %s", res.TempatLahir)
	}
	if res.Hobi != "Memancing" {
		t.Errorf("Expected Hobi original Memancing, got %s", res.Hobi)
	}
	if res.TujuanJepang != "Mencari pengalaman" {
		t.Errorf("Expected TujuanJepang original, got %s", res.TujuanJepang)
	}
	if res.RencanaPulang != "Membuka usaha" {
		t.Errorf("Expected RencanaPulang original, got %s", res.RencanaPulang)
	}
	if res.Pendidikan[0].Jurusan != "Teknik Mesin" {
		t.Errorf("Expected Jurusan original, got %s", res.Pendidikan[0].Jurusan)
	}
	if res.Pekerjaan[0].Rincian != "Operator Produksi" {
		t.Errorf("Expected Rincian original, got %s", res.Pekerjaan[0].Rincian)
	}
	if res.Keluarga[0].Pekerjaan != "Petani" {
		t.Errorf("Expected Keluarga.Pekerjaan original Petani, got %s", res.Keluarga[0].Pekerjaan)
	}
	t.Logf("Sukses test translate service! provider=%s model=%s ver=%s", provider, model, ver)
}
