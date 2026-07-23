import os

files = [
    "real_qs_part1_storage.md",
    "real_qs_part2_cpp.md",
    "real_qs_part3_golang.md",
    "real_qs_part4_dsa.md",
    "real_qs_part5_behavioral.md"
]

base_dir = "/home/rohit/go_lang_code/system_design/"
master_file = os.path.join(base_dir, "cohesity_100_ultimate_guide.md")

master_contents = "# The Cohesity & Veritas 100 Question Master Guide\n\n"
master_contents += "> *Compiled from Staff-Level architectural interviews focusing on C++, Go, and Distributed Storage.*\n\n---\n\n"

for f_name in files:
    path = os.path.join(base_dir, f_name)
    if os.path.exists(path):
        with open(path, "r") as f:
            master_contents += f.read() + "\n\n---\n\n"

with open(master_file, "w") as f:
    f.write(master_contents)

print("Master guide fully rebuilt and formatted correctly.")
