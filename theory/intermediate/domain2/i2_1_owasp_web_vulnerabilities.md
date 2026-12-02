# i2.1 Web & Application Attacks (OWASP Top 10: SQLi, XSS, CSRF, IDOR)

## 1. Core Technical Theory

Web applications frequently fail at input validation and access control boundaries ([OWASP Top 10:2021](https://owasp.org/Top10/)):

- **SQL Injection (SQLi):** Occurs when untrusted input alters SQL query syntax (`' OR '1'='1`). Defense: always use **parameterized queries / prepared statements**, never string concatenation ([OWASP SQLi Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)).
- **Cross-Site Scripting (XSS):** Malicious JavaScript injected into a page executes in another user's browser, stealing session cookies or tokens. Defense: context-aware **output encoding** and **Content-Security-Policy (CSP)** ([OWASP XSS Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)).
- **Cross-Site Request Forgery (CSRF):** Tricks a logged-in user's browser into sending an unintended state-changing request. Defense: **SameSite cookies** and **anti-CSRF tokens** ([OWASP CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)).
- **Insecure Direct Object Reference (IDOR):** Accessing another user's record by changing an ID parameter; prevented by verifying ownership server-side.

## 2. Practical Defense & Triage

- Inspect HTTP parameters, `Referer`/`Origin` headers, and error spikes (`500` on DB queries) in WAF/API logs to separate active exploitation from harmless malformed requests.

## 3. References

- [OWASP Top 10:2021](https://owasp.org/Top10/)
- [OWASP SQL Injection Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)
- [OWASP Cross-Site Scripting Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
- [OWASP CSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
