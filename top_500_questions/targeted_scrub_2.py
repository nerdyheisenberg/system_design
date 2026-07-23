import re

with open("/home/rohit/go_lang_code/system_design/cohesity_100_ultimate_guide.md", "r") as f:
    text = f.read()

# Nuke the remaining generated technical adverbs
adverbs = [
    'specifically', 'rigidly', 'forcefully', 'incrementally', 'sequentially', 
    'naturally', 'statically', 'Alternatively', 'definitively', 'universally', 
    'intrinsically', 'simultaneously', 'symmetrically', 'neutrally', 'directly', 
    'blindly', 'permanently', 'thoroughly', 'deeply', 'automatically', 
    'indefinitely', 'asynchronously', 'previously', 'evenly', 'idempotently', 
    'inherently', 'autonomously'
]

for adv in adverbs:
    text = re.sub(r'\b' + adv + r'\b', '', text, flags=re.IGNORECASE)
    
text = re.sub(r' +', ' ', text)
text = text.replace(' .', '.')
text = text.replace(' ,', ',')

with open("/home/rohit/go_lang_code/system_design/cohesity_100_ultimate_guide.md", "w") as f:
    f.write(text)
    
print("All remaining technical adverbs scrubbed.")
