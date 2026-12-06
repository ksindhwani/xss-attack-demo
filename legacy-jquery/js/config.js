// Shared across every legacy page. Point these at your backend / attacker
// server if you're not running the default docker-compose ports.
var API_BASE = 'http://localhost:8080';
var ATTACKER_BASE = 'http://localhost:4000';

// Fetches the current Vulnerable/Fixed switches and calls back with a
// lookup function: isVulnerable('attribute_xss') -> true/false.
function loadFlags(callback) {
  $.getJSON(API_BASE + '/api/vuln-flags', function (flags) {
    function isVulnerable(key) {
      for (var i = 0; i < flags.length; i++) {
        if (flags[i].key === key) return flags[i].enabled;
      }
      return true; // fail open to "vulnerable", same as the backend default
    }
    callback(isVulnerable, flags);
  }).fail(function () {
    callback(function () { return true; }, []);
  });
}
