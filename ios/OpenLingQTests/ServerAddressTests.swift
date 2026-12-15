import Testing
@testable import OpenLingQ

struct ServerAddressTests {
    @Test(arguments: [
        ("localhost:8000", "http://localhost:8000"),
        ("  localhost:8000/  ", "http://localhost:8000"),
        ("192.168.1.20:8000", "http://192.168.1.20:8000"),
        ("nas.local", "http://nas.local"),
        ("lingq.home.arpa", "http://lingq.home.arpa"),
        ("[::1]:8000", "http://[::1]:8000"),
        ("openlingq.example.com", "https://openlingq.example.com"),
        ("OpenLingQ.Example.com/", "https://openlingq.example.com"),
        ("http://openlingq.example.com", "http://openlingq.example.com"),
        ("https://example.com/lingq/", "https://example.com/lingq"),
        ("https://example.com/api/v1", "https://example.com"),
        ("HTTPS://example.com/login?x=1", "https://example.com"),
    ])
    func normalizes(input: String, expected: String) {
        #expect(ServerAddress.normalize(input)?.absoluteString == expected)
    }

    @Test(arguments: ["", "   ", "ftp://example.com", "not a server", "https://"])
    func rejects(input: String) {
        #expect(ServerAddress.normalize(input) == nil)
    }
}
