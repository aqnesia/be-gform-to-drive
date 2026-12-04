package translate

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"automate-gform-drive/internal/config"
	"automate-gform-drive/internal/student"
)

type Service struct {
	provider Provider
	glossary *Glossary
}

func NewService(cfg *config.Config, glossaryPath string) (*Service, error) {
	var glossary *Glossary
	if glossaryPath != "" {
		g, err := LoadGlossary(glossaryPath)
		if err != nil {
			slog.Warn("gagal memuat glossary, melanjutkan tanpa glossary", "error", err)
		} else {
			glossary = g
		}
	}

	var p Provider
	switch strings.ToLower(cfg.LLMProvider) {
	case "google", "gtranslate", "google-translate":
		baseURL := cfg.GoogleTranslateURL
		if baseURL == "" {
			baseURL = cfg.LLMBaseURL
		}
		if baseURL == "" {
			baseURL = "http://lpk_aqnesia_g-translate-service:8080"
		}
		p = NewGoogleTranslateProvider(baseURL)
	case "openai":
		p = NewOpenAIProvider(cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMBaseURL)
	case "gemini":
		fallthrough
	default:
		p = NewGeminiProvider(cfg.LLMAPIKey, cfg.LLMModel)
	}

	return &Service{
		provider: p,
		glossary: glossary,
	}, nil
}

// TranslateCV menerjemahkan hanya field yang belum diisi (mis. katakana nama jika kosong) dan mempertahankan seluruh isian original peserta
func (s *Service) TranslateCV(ctx context.Context, cv *student.CVData) (*student.CVData, string, string, string, error) {
	if s.provider == nil {
		return cv, "none", "none", PromptVersion, nil
	}

	needNamaKatakana := strings.TrimSpace(cv.NamaKatakana) == "" && strings.TrimSpace(cv.NamaRomaji) != ""
	needPanggilanKatakana := strings.TrimSpace(cv.PanggilanKatakana) == "" && strings.TrimSpace(cv.PanggilanRomaji) != ""
	needTargetTabungan := strings.TrimSpace(cv.TargetTabungan) != ""

	// Pastikan PanggilanRomaji terisi jika kosong
	if strings.TrimSpace(cv.PanggilanRomaji) == "" {
		fields := strings.Fields(cv.NamaRomaji)
		if len(fields) > 0 {
			cv.PanggilanRomaji = fields[0]
		}
	}

	// Jika tidak ada field yang perlu diterjemahkan, langsung kembalikan tanpa memanggil provider eksternal
	if !needNamaKatakana && !needPanggilanKatakana && !needTargetTabungan {
		if cv.PanggilanKatakana != "" && cv.PanggilanRomaji != "" {
			cv.Panggilan = fmt.Sprintf("%s\n%s", cv.PanggilanKatakana, strings.ToUpper(cv.PanggilanRomaji))
		} else if cv.PanggilanKatakana != "" {
			cv.Panggilan = cv.PanggilanKatakana
		}
		return cv, "none", "none", PromptVersion, nil
	}

	payload := &TranslationPayload{
		TargetTabungan: cv.TargetTabungan,
	}
	if needNamaKatakana {
		payload.NamaRomaji = cv.NamaRomaji
	}
	if needPanggilanKatakana {
		payload.Panggilan = cv.PanggilanRomaji
	}

	resp, err := s.provider.Translate(ctx, payload, "")
	if err != nil {
		return nil, "", "", "", fmt.Errorf("error terjemahan LLM (%s): %w", s.provider.Name(), err)
	}

	// Terapkan hasil terjemahan hanya untuk field yang memang kosong/diminta
	if needNamaKatakana && resp.NamaKatakana != "" {
		cv.NamaKatakana = resp.NamaKatakana
	}
	if needPanggilanKatakana && resp.Panggilan != "" {
		cv.PanggilanKatakana = resp.Panggilan
	}
	if cv.PanggilanKatakana != "" && cv.PanggilanRomaji != "" {
		cv.Panggilan = fmt.Sprintf("%s\n%s", cv.PanggilanKatakana, strings.ToUpper(cv.PanggilanRomaji))
	} else if cv.PanggilanKatakana != "" {
		cv.Panggilan = cv.PanggilanKatakana
	}

	if resp.TargetTabungan != "" {
		cv.TargetTabungan = resp.TargetTabungan
	}

	// Field yang dipertahankan 100% ORIGINAL sesuai isian peserta (masukan Sensei Jepang):
	// - TempatLahir (出身地)
	// - Alamat (現住所)
	// - Keahlian (得意・特技), Kelebihan (長所), Kekurangan (短所), Hobi (趣味)
	// - TujuanJepang (志望動機), RencanaPulang (帰国後の予定)
	// - Pendidikan.Jurusan (専門), Pekerjaan.Perusahaan (会社名), Pekerjaan.Rincian (仕事内容)
	// - Keluarga.Nama (家族の名前), Keluarga.Pekerjaan (職業)

	return cv, s.provider.Name(), s.provider.Model(), s.provider.PromptVersion(), nil
}
