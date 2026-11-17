import csv
import random
import string
import secrets

MIN_USER_LEN = 4
MAX_USER_LEN = 18

MIN_PASS_LEN = 8
MAX_PASS_LEN = 24

TOTAL_DATA_ROWS = 500

def random_string(min_len, max_len, alphabet):
    """Generate a random string with length in [min_len, max_len] (inclusive)."""
    length = random.randint(min_len, max_len)
    return ''.join(secrets.choice(alphabet) for _ in range(length))

def generate_credentials(num_rows, filename="credentials.csv"):
    # Usernames: lowercase letters + digits (safe for most validation rules)
    username_alphabet = string.ascii_lowercase + string.digits
    # Passwords: full printable mix for realistic testing
    password_alphabet = string.ascii_letters + string.digits + "!@#$%^&*"

    with open(filename, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow(["username", "password"])  # header — must match Postman variables

        for _ in range(num_rows):
            username = random_string(MIN_USER_LEN, MAX_USER_LEN, username_alphabet)
            password = random_string(MIN_PASS_LEN, MAX_PASS_LEN, password_alphabet)
            writer.writerow([username, password])

    print(f"Wrote {num_rows} rows to {filename}")

if __name__ == "__main__":
    generate_credentials(num_rows=TOTAL_DATA_ROWS, filename="credentials.csv")
