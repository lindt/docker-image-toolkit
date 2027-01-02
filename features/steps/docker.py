from behave import given, when, then
from difflib import ndiff
from subprocess import check_call, check_output, DEVNULL, Popen, PIPE, run
from glob import glob
import os.path
import os
import re
import shlex


def _host_platform():
    machine = os.uname().machine
    if machine in ('aarch64', 'arm64'):
        return 'linux/arm64'
    if machine == 'x86_64':
        return 'linux/amd64'
    raise AssertionError(f'unsupported architecture {machine}')


def _toolkit_command(command):
    return [
        'docker',
        'run',
        '--rm',
        '--platform',
        _host_platform(),
        '-v',
        f'{os.getcwd()}/build/docker-image-toolkit:/bin/docker-image-toolkit',
        'alpine:3.25',
    ] + command.split(' ')


@when('I apply «{command}» with the builder')
def apply_with_builder(context, command):
    parts = shlex.split(command)
    tag = None
    if '--tag' in parts:
        tag = parts[parts.index('--tag') + 1]
    if tag:
        run(['docker', 'rmi', '-f', tag], stdout=DEVNULL, stderr=DEVNULL)
    completed = run(
        [
            'docker',
            'run',
            '--rm',
            '--platform',
            _host_platform(),
            '-v',
            f'{os.getcwd()}/build/docker-image-toolkit:/bin/docker-image-toolkit',
            '-v',
            '/var/run/docker.sock:/var/run/docker.sock',
            'alpine:3.25',
        ]
        + parts,
        stdout=PIPE,
        stderr=PIPE,
        text=True,
    )
    if tag:
        run(['docker', 'rmi', '-f', tag], stdout=DEVNULL, stderr=DEVNULL)
    assert completed.returncode == 0, completed.stdout + completed.stderr
    context.result = completed.stdout.strip()


@when('I execute «{command}»')
def execute(context, command):
    context.result = check_output(_toolkit_command(command), encoding='utf-8').strip()


@when('I execute «{command}» and it fails')
def execute_failing(context, command):
    completed = run(
        _toolkit_command(command),
        stdout=PIPE,
        stderr=PIPE,
        text=True,
    )
    assert completed.returncode != 0, completed.stdout + completed.stderr
    # Docker prints pull progress around the toolkit's own error line.
    errors = [
        line for line in completed.stderr.splitlines() if line.startswith("Error:")
    ]
    context.result = "\n".join(errors)


@then('I get')
def ensure_result(context):
    diff = ndiff(
        context.text.splitlines(keepends=True),
        context.result.splitlines(keepends=True),
    )
    message = (
        ''.join(diff) if 'diff' in os.environ else f'{context.text} != {context.result}'
    )
    assert context.text.strip() == context.result.strip(), message


@given('a file «{path}» is created')
def create_file(context, path):
    check_call(["mkdir", "-p", "build"])
    with open(f"build/{path}", "w", encoding="utf-8") as file:
        file.write(context.text)


@given("created a Docker build description like this")
def create_dockerfile(context):
    check_call(["mkdir", "-p", "build"])
    with open("build/Dockerfile", "w", encoding="utf-8") as file:
        file.write(context.text)


@given("I built this docker image")
@when("I build this docker image")
def build_docker_image(context):
    check_call(["cp", "-r", "src", "build"])

    completed = run(
        [
            "docker",
            "build",
            "--file=build/Dockerfile",
            "-t=docker-image-toolkit",
            "build",
        ],
        stdout=PIPE,
        stderr=PIPE,
        text=True,
        errors="replace",
    )
    if completed.returncode != 0:
        raise AssertionError(completed.stdout + completed.stderr)


@given("it needs {size} MB")
@then("it needs {size} MB")
def measure_size(context, size):
    export_files()
    actual = os.path.getsize("build/docker-image-toolkit.tar") / 1024 / 1024
    expected = float(size)
    # Package builds differ by a few hundred KB across amd64 and arm64.
    assert abs(actual - expected) < 0.3, f"{actual:.1f} != {size}"


@then("instantiating this image in the background with")
def instantiate_in_background(context):
    assert len(list(context.table)) == 1
    (row,) = list(context.table)
    options = []
    if "options" in row.headings:
        options = row["options"].split(" ")
    command = []
    if "command" in row.headings:
        command = row["command"].split(" ")
    try:
        check_call(
            ["docker", "stop", "docker-image-toolkit"],
            stdout=PIPE if 'verbose' in os.environ else DEVNULL,
            stderr=PIPE if 'verbose' in os.environ else DEVNULL,
        )
    except:
        ...
    try:
        check_call(
            ["docker", "rm", "docker-image-toolkit"],
            stdout=PIPE if 'verbose' in os.environ else DEVNULL,
            stderr=PIPE if 'verbose' in os.environ else DEVNULL,
        )
    except:
        ...
    context.process = Popen(
        ["docker", "run", "--rm", "--name=docker-image-toolkit"]
        + options
        + ["docker-image-toolkit"]
        + command,
        stdout=PIPE if 'verbose' in os.environ else DEVNULL,
        stderr=PIPE if 'verbose' in os.environ else DEVNULL,
    )
    import time

    time.sleep(1)


def _normalized(value):
    # Gherkin formatters strip trailing whitespace, and some pages keep it.
    return "\n".join(line.rstrip() for line in value.strip().splitlines())


@then('running «{command}» results in')
def check_output_of_command(context, command):
    out = check_output(command.split(" ")).decode("utf-8")  # TODO: shlex
    assert _normalized(out) == _normalized(
        context.text
    ), f"{out} does not match {context.text}"


def _listed_files(text):
    """Split a file list into required paths and ``? name`` paths.

    A ``?`` line may be absent. OpenJDK ships different SIMD libraries
    on amd64 and arm64, and export copies only the one that was loaded.
    """
    required = []
    optional = []
    for line in canonical_arch(text).splitlines():
        line = line.strip()
        if not line:
            continue
        if line.startswith("? "):
            optional.append(line[2:])
        else:
            required.append(line)
    return required, optional


@then("it contains the following files")
@then("the image contains the following files")
def check_files(context):
    actual = sort_lines(canonical_arch(export_files()))
    actual = "\n".join(dict.fromkeys(actual.splitlines()))
    required, optional = _listed_files(context.text.strip())
    if optional:
        actual_set = set(filter(None, actual.splitlines()))
        missing = sorted(set(required) - actual_set)
        extra = sorted(actual_set - set(required) - set(optional))
        assert not missing and not extra, f"missing {missing} extra {extra}"
        return
    expected = sort_lines("\n".join(required))
    expected = "\n".join(dict.fromkeys(expected.splitlines()))
    if '...' in context.text:
        # use regex
        print(expected.replace('.', '\\.').replace('-', '\\-').replace('...', '.*'))
        assert False, (
            expected.replace('.', '\\.').replace('-', '\\-').replace('\\.\\.\\.', '.*')
        )
        assert re.match(
            expected.replace('.', '\\.').replace('-', '\\-').replace('\\.\\.\\.', '.*'),
            actual,
        ), f"{actual} does not match {expected}"
    else:
        message = (
            ''.join(
                ndiff(
                    actual.splitlines(keepends=True), expected.splitlines(keepends=True)
                )
            )
            if 'diff' in os.environ
            else f"{actual} does not match {expected}"
        )
        assert actual == expected, message


@then('instantiating the image with command «{command}» results in')
def check_output_of_docker(context, command):
    out = canonical_arch(
        check_output(
            ["docker", "run", "--rm", "docker-image-toolkit"] + command.split(" ")
        ).decode("utf-8")
    ).strip()  # TODO: shlex
    assert out == context.text.strip(), f"{out} does not match {context.text}"


@then('instantiating the image as user «{user}» with command «{command}» results in')
def check_output_as_user(context, user, command):
    out = canonical_arch(
        check_output(
            ["docker", "run", "--rm", "--user", user, "docker-image-toolkit"]
            + command.split(" ")
        ).decode("utf-8")
    ).strip()  # TODO: shlex
    assert out == context.text.strip(), f"{out} does not match {context.text}"


@given('it contains {amount:d} files')
@then('it contains {amount:d} files')
def ensure_files(context, amount):
    for file in export_files().splitlines():
        print(f' - {file}')
    actual = len(export_files().splitlines())
    assert actual == amount, f'{actual} != {amount}'
    base_line = get_base_line()
    print(f'base: {len(base_line)}')


def get_base_line():
    check_call(['mkdir', '-p', 'build'])
    with open('build/Dockerfile', 'w', encoding='utf-8') as file:
        file.write('FROM alpine:3.25')
    check_call(
        ['docker', 'build', '--file=build/Dockerfile', '--tag=scratch-base', 'build']
    )

    return export_files(destination='build/scratch', image='scratch-base').splitlines()


@then('it contains no links')
def ensure_no_links(context):
    links = [
        path
        for path in export_files().splitlines()
        if os.path.islink(f'build/export/{path}')
    ]
    assert not links


@then('it contains the following links')
def ensure_links(context):
    links = [
        f'{path} -> {os.readlink(f"build/export/{path}")}'
        for path in export_files().splitlines()
        if os.path.islink(f'build/export/{path}')
    ]

    actual = '\n'.join(sorted(links))
    expected = context.text.strip()
    assert actual == expected, f'{actual} != {expected}'


def export_files(destination='build/export', image='docker-image-toolkit'):
    def is_system_file(path):  # TODO: diff from scratch
        if path.startswith(f"{destination}/etc"):
            return True
        if path.startswith(f"{destination}/proc"):
            return True
        if path.startswith(f"{destination}/sys"):
            return True
        return path.startswith(f"{destination}/dev")

    container = (
        check_output(["docker", "create", image, "not-specified"])
        .decode("utf-8")
        .strip()
    )
    try:
        check_call(["rm", "-rf", destination])
        check_call(["mkdir", "-p", destination])

        check_call(["docker", "export", container, "-o", f"build/{image}.tar"])
        check_call(["tar", "xf", f"build/{image}.tar", "-C", destination])
        lena = len(f"{destination}/")
        return "\n".join(
            file[lena:]
            for file in glob(f"{destination}/**", recursive=True)
            if not is_system_file(file) and not os.path.isdir(file)
        ).strip()
    finally:
        check_call(
            ["docker", "rm", "-f", container],
            stdout=DEVNULL,
            stderr=DEVNULL,
        )


def sort_lines(value):
    return '\n'.join(sorted(value.splitlines()))


def canonical_arch(value):
    """Rewrite arm64 paths so expectations can stay in the amd64 form used by CI."""
    value = value.replace("ld-musl-aarch64.so.1", "ld-musl-x86_64.so.1")
    value = value.replace("aarch64-linux-gnu", "x86_64-linux-gnu")
    value = value.replace("ld-linux-aarch64.so.1", "ld-linux-x86-64.so.2")
    value = value.replace("lib/ld-linux-x86-64.so.2", "lib64/ld-linux-x86-64.so.2")
    value = value.replace(
        "cpython-314-aarch64-linux-musl", "cpython-314-x86_64-linux-musl"
    )
    return value.replace(
        "cpython-314-aarch64-linux-gnu", "cpython-314-x86_64-linux-gnu"
    )
