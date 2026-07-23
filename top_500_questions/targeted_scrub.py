import re

with open("/home/rohit/go_lang_code/system_design/cohesity_100_ultimate_guide.md", "r") as f:
    text = f.read()

# Target removal of common redundant adverbs
adverbs = [
    "precisely", "completely", "strictly", "natively", "organically", "safely", 
    "explicitly", "effectively", "efficiently", "seamlessly", "properly", 
    "gracefully", "successfully", "fluently", "flawlessly", "mathematically",
    "intelligently", "dynamically", "structurally", "physically", "securely",
    "perfectly", "optimally", "brilliantly", "thoughtfully", "playfully",
    "cleverly", "reliably", "logically", "magically", "accurately",
    "comfortably", "peacefully", "harmoniously", "clearly", "purely",
    "beautifully", "cleanly", "effortlessly", "neatly", "elegantly", "nicely",
    "implicitly", "globally", "absolutely", "entirely", "subsequently", "ideally",
    "intuitively", "exactly", "strictly", "immediately", "significantly",
    "unconditionally", "actively", "exclusively", "typically", "heavily",
    "fundamentally", "identically", "continuously", "symetrically"
]

for adv in adverbs:
    text = re.sub(r'\b' + adv + r'\b', '', text, flags=re.IGNORECASE)
    
# Fix double spaces left from deletion
text = re.sub(r' +', ' ', text)
text = text.replace(' .', '.')
text = text.replace(' ,', ',')

# Let's count remaining 'ly' words just to see what's left
remaining = set(re.findall(r'\b\w+ly\b', text, re.IGNORECASE))
print("Remaining acceptable 'ly' words:", remaining)

with open("/home/rohit/go_lang_code/system_design/cohesity_100_ultimate_guide.md", "w") as f:
    f.write(text)
