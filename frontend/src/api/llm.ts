export class LLMFailure extends Error {
  static fromCode(code: unknown): LLMFailure | undefined {
    switch (code) {
      case 'llm_rejected':
        return new LLMFailure(
          'Claude ayarı hatalı (anahtar veya model). Yöneticiye bildir.',
        )
      case 'llm_unavailable':
        return new LLMFailure(
          "Claude'a şu an ulaşılamıyor. Biraz sonra tekrar dene.",
        )
    }
  }
}
