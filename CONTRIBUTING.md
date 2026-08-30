# How to Contribute

We'd love to accept your patches and contributions to this project. There are just a few small guidelines you need to follow.

## Contributor License Agreement

Contributions to this project must be accompanied by a Contributor License Agreement (CLA). You (or your employer) retain the copyright to your contribution; this simply gives us permission to use and redistribute your contributions as part of the project. 

You generally only need to submit a CLA once, so if you've already submitted one (even if it was for a different project), you probably don't need to do it again.

## Code reviews

All submissions, including submissions by project members, require review. We use GitHub pull requests for this purpose. Consult [GitHub Help](https://help.github.com/articles/about-pull-requests/) for more information on using pull requests.

## Community Guidelines

This project follows [Google's Open Source Community Guidelines](https://opensource.google.com/conduct/).

## Development Setup

### Prerequisites
- Go 1.10 or higher
- Docker (for building in container)

### Building
To build the project:
```bash
./scripts/build
```

To run tests:
```bash
./test
```

To build with Docker:
```bash
./build-docker
```

### Running the Project

To run the daemon:
```bash
./padled
```

To use the client:
```bash
./padlectl
```
