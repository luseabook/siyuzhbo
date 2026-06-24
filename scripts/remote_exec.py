import argparse
from pathlib import Path

import paramiko


def connect(host: str, username: str, password: str) -> paramiko.SSHClient:
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(
        hostname=host,
        username=username,
        password=password,
        timeout=20,
        banner_timeout=20,
        auth_timeout=20,
    )
    return client


def upload_files(client: paramiko.SSHClient, mappings: list[tuple[str, str]]) -> None:
    sftp = client.open_sftp()
    try:
        for local, remote in mappings:
            sftp.put(local, remote)
            print(f"uploaded {local} -> {remote}")
    finally:
        sftp.close()


def write_text_files(client: paramiko.SSHClient, mappings: list[tuple[str, str]]) -> None:
    sftp = client.open_sftp()
    try:
        for local, remote in mappings:
            content = Path(local).read_text(encoding="utf-8").replace("\r\n", "\n")
            with sftp.file(remote, "w") as handle:
                handle.write(content)
            print(f"wrote text {local} -> {remote}")
    finally:
        sftp.close()


def exec_command(client: paramiko.SSHClient, command: str, timeout: int) -> int:
    stdin, stdout, stderr = client.exec_command(command, timeout=timeout)
    out = stdout.read().decode("utf-8", errors="replace")
    err = stderr.read().decode("utf-8", errors="replace")
    status = stdout.channel.recv_exit_status()
    if out:
        print(out, end="" if out.endswith("\n") else "\n")
    if err:
        print(err, end="" if err.endswith("\n") else "\n")
    print(f"REMOTE_EXIT_STATUS={status}")
    return status


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", required=True)
    parser.add_argument("--username", required=True)
    parser.add_argument("--password", required=True)
    parser.add_argument("--timeout", type=int, default=600)
    parser.add_argument("--command")
    parser.add_argument("--command-file")
    parser.add_argument("--upload", nargs=2, action="append", metavar=("LOCAL", "REMOTE"))
    parser.add_argument("--write-text", nargs=2, action="append", metavar=("LOCAL", "REMOTE"))
    parser.add_argument("--ignore-status", action="store_true")
    args = parser.parse_args()

    client = connect(args.host, args.username, args.password)
    try:
        if args.upload:
            upload_files(client, args.upload)
        if args.write_text:
            write_text_files(client, args.write_text)
        if args.command or args.command_file:
            command = args.command
            if args.command_file:
                command = Path(args.command_file).read_text(encoding="utf-8")
            if command is None:
                return 0
            status = exec_command(client, command, args.timeout)
            return 0 if args.ignore_status else status
        return 0
    finally:
        client.close()


if __name__ == "__main__":
    raise SystemExit(main())
