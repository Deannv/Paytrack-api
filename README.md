# Paytrack
1. Design decision
- Memilih plain Terraform dibandingkan dengan membuat module karena dengan demikian cluster, node group, IAM role dan networking bisa terlihat dan mudah untuk direview. 
- API private, hanya bisa diakses melalui secure VPN (443).
- Access hanya menggunakan admin IAM role (kubectl) sebagai implementasi standard least privilege.
- Pod memiliki least privilege dengan membatasi eskalasi access dan dijalankan sebagai non-root.
- Pod replica dibuat untuk meminimalisir downtime dengan 2 replicas dan strategi rollout update.
- Enkripsi menggunakan KMS AWS.
- Secrets diletakkan di AWS Secrets Manager
2. Asumsi
- VPC sudah tersedia beserta private subnet di multiple zones.
- App memiliki endpoint /healthz
- S3 state bucket tersedia untuk Terraform
3. Validasi
- Menggunakan kubeconform untuk kubernetes
- Checkov untuk infra dan k8s, beberapa scan harus dilewatkan karena tidak ada cloud dan aplikasi asli yang dapat dicoba.
- CI hanya untuk cek format, validasi syntax dan security scan.
4. AI tools
- AI digunakan untuk research versi package yang diimplementasikan
- AI digunakan untuk menemukan syntax atau template pada dokumentasi resmi, menghemat waktu.
- AI digunakan untuk membuat aplikasi (Go).