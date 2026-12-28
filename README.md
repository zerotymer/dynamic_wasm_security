# dynamic_wasm_security

- [관리자 API용 동적 WASM 게이트웨이 명세 v0.5](SPEC.md)
- [계약 증서, 매니페스트, WASM ABI 및 요청 통신 규격 v1](PROTOCOL.md)
- [공통 직렬화 테스트 벡터](vectors.json)

## PoC 기술 스택과 구조

| 경로 | 기술과 역할 | 상태 |
| --- | --- | --- |
| `internal/protocol` | Go 표준 라이브러리로 게이트웨이의 서명 입력 재구성 | 구현 |
| `web` | 브라우저용 JavaScript ES 모듈로 고정 순서 입력 생성, Node.js로 테스트 | 구현 |
| `wasm` | Rust의 wasm32-unknown-unknown 대상으로 ABI v1 변환 모듈 빌드 | 예정 |
| `cmd/gateway`, `cmd/issuer` | Go HTTP 서비스로 요청 검증과 계약 발급을 분리 | 예정 |
| `internal/state` | Redis 기반 공유 nonce 및 사용량 관리 | 예정 |

첫 단계에서는 외부 패키지 없이 브라우저와 게이트웨이의 직렬화 코드를 독립적으로 검증한다. Node.js는 테스트에만 사용한다. 다음 단계에서는 Rust 모듈의 실제 출력을 Go가 사용하는 동일한 기대값과 비교한다.

## 로컬 검증

Go 1.24 이상, Node.js 24, Make가 필요하다. 저장소 루트에서 실행한다.

```sh
make test
```

개별 실행은 `go test ./internal/protocol -run TestVectors` 또는 `node web/encode.test.mjs`를 사용한다. 현재 테스트 범위는 공통 벡터의 입력과 출력, UTF-8 바이트 길이, 16 KiB 상한, 잘못된 순번 및 문자열이다. 실제 WASM 실행, 서명 검증, HTTP 통합과 성능 측정은 아직 포함하지 않는다.
