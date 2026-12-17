"""Run the pinned upstream persona generator without installing PlatformIO."""
import pathlib
import runpy
import sys
project, build, persona = sys.argv[1:]
class BuildEnv(dict):
    def subst(self, key):
        if key != "$BUILD_DIR":
            raise ValueError(f"Unexpected upstream substitution: {key}")
        return build
    def Append(self, **_):
        pass
    def GetProjectOption(self, key, default=""):
        return persona if key == "custom_persona" else default
env = BuildEnv(PROJECT_DIR=project)
tools = pathlib.Path(project) / "tools"
sys.path.insert(0, str(tools))
def import_platformio_symbol(key):
    if key != "env":
        raise ValueError(f"Unexpected upstream import: {key}")
runpy.run_path(str(tools / "platformio_generate_persona_assets.py"),
               init_globals={"Import": import_platformio_symbol, "env": env})
