# TODO List

## Configuration
- [ ] **Configuration**: Move hardcoded constants to configuration file (YAML/JSON) or (environment variables?)
  - Socket path, HTTP port, aggregation window, history size
  - Add support for config file loading with fallback to defaults

## Runtime
- [ ] **Implement logging levels**: Add DEBUG, INFO, WARN, ERROR levels with configurable verbosity
- [ ] **Add input validation**: Validate incoming telemetry data against expected ranges

## Testing
- [ ] **Add unit tests**: Create tests for all packages

## Deployment
- [ ] **Add Docker support**: Dockerfile for containerization