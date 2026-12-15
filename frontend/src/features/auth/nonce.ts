// Google IDトークンのリプレイ対策用nonce
// Googleにはハッシュ値、バックエンドには元の値を送る（バックエンドが SHA-256 で照合する）

import * as Crypto from 'expo-crypto';

export interface Nonce {
  raw: string;
  hashed: string;
}

export async function createNonce(): Promise<Nonce> {
  const bytes = Crypto.getRandomBytes(32);
  const raw = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  const hashed = await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256, raw, {
    encoding: Crypto.CryptoEncoding.HEX,
  });
  return { raw, hashed };
}
