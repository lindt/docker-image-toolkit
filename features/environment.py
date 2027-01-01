from subprocess import DEVNULL, check_call, run


def before_scenario(context, _):
    check_call(["rm", "-rf", "build"])
    check_call(["bin/build_elf"])


def after_scenario(context, _):
    process = getattr(context, "process", None)
    if process is not None and process.poll() is None:
        process.kill()
        process.wait()
    # A background server is started with --name and may outlive the client.
    run(
        ["docker", "rm", "-f", "docker-image-toolkit"],
        stdout=DEVNULL,
        stderr=DEVNULL,
        check=False,
    )
