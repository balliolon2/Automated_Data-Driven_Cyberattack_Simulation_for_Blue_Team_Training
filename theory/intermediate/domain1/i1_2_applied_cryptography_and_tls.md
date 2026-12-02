# i1.2 Applied Cryptography: Hashing, AES/RSA & TLS/PKI

## 1. Core Technical Theory

Choosing the right cryptographic primitive prevents data exposure and tampering ([OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):

- **Symmetric Encryption (AES-256-GCM):** Uses one shared secret key for both encryption and authenticated integrity (AEAD). Ideal for encrypting database fields, disks, and bulk traffic.
- **Asymmetric Cryptography (RSA / ECC) & PKI:** Uses a public/private key pair for key exchange and digital signatures. Certificate Authorities (CAs) bind a domain's public key to an X.509 certificate.
- **Hashing vs. Password Hashing:**
  - **SHA-256 / SHA-3:** Fast, one-way integrity digests for verifying file checksums or API webhooks.
  - **Argon2id / bcrypt:** Intentionally slow, salted key-derivation functions required for storing user passwords safely.
- **Transport Layer Security (TLS 1.3)** ([OWASP TLS Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)): Protects data in transit with forward secrecy and server authentication, retiring weak protocols (TLS 1.0/1.1) and ciphers (RC4, 3DES).

## 2. Practical Defense & Triage

- Never store passwords with raw SHA-256 or reversible AES; use `Argon2id` or `bcrypt`.
- In SIEM/proxy logs, flag TLS downgrade attempts, expired certificates, or self-signed root CAs installed on endpoints (`MITRE` / PKI anomalies).

## 3. References

- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [OWASP Transport Layer Security (TLS) Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
