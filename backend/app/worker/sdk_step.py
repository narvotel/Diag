"""Runtime provider for an SDK-compiled, independently resumable step."""


def bind(program, run, node_id, step, binding):
    pid = binding["process"]
    dependency = program["processes"][pid]["nodes"]["invoke"]["dependency"]
    identity = tuple(dependency[key] for key in ("interfaceId", "version", "contractDigest"))

    def execute(ctx):
        errors = []

        def provide(_):
            try:
                branch = ctx.execute(node_id, step)
                return {"_sdkExit": binding["routes"][branch]}
            except Exception as exc:
                # Preserve the original traceback and scheduler control exceptions.
                errors.append(exc)
                raise

        result = run(pid, providers={identity: provide})
        if errors:
            raise errors[0]
        if result["failed"]:
            raise RuntimeError(next((e["message"] for e in result["events"] if e["type"] == "error"),
                                    "SDK 节点执行失败"))
        return binding["exits"][result["events"][-1]["nodeId"]]

    return execute
