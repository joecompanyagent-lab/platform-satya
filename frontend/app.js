// Platform Satya Interactive Application Logic

function switchTab(tabId) {
  // Hide all tabs
  document.querySelectorAll('.page-tab').forEach(tab => {
    tab.classList.remove('active');
  });

  // Deactivate all nav buttons
  document.querySelectorAll('.nav-btn').forEach(btn => {
    btn.classList.remove('active');
  });

  // Activate selected tab
  const selectedTab = document.getElementById(`tab-${tabId}`);
  if (selectedTab) {
    selectedTab.classList.add('active');
  }

  // Activate matching button
  event.target.classList.add('active');
}

function toggleTheme() {
  const html = document.documentElement;
  const currentTheme = html.getAttribute('data-theme');
  const newTheme = currentTheme === 'dark' ? 'light' : 'dark';
  html.setAttribute('data-theme', newTheme);
  
  const themeBtn = document.querySelector('.theme-btn');
  themeBtn.textContent = newTheme === 'dark' ? '🌙' : '☀️';
}

function changeTenant(tenantValue) {
  const badge = document.querySelector('.tenant-badge');
  if (badge) {
    badge.textContent = `Tenant: ${tenantValue.toUpperCase()}`;
  }
  alert(`Tenant aktif berhasil diubah ke ${tenantValue}`);
}

// Handler 1: Check-in Scanner
function handleCheckin(event) {
  event.preventDefault();
  const ticketId = document.getElementById('scanTicketId').value;
  const eventId = document.getElementById('scanEventId').value;

  const output = document.getElementById('checkinResultOutput');
  output.style.display = 'block';

  if (!ticketId) {
    output.textContent = "Error: Nomor Tiket tidak boleh kosong.";
    return;
  }

  output.textContent = JSON.stringify({
    code: "SUCCESS",
    message: "Verifikasi Tiket & Check-in Berhasil!",
    data: {
      ticket_id: ticketId,
      event_id: eventId,
      attendee_name: "Budi Santoso",
      checkin_time: new Date().toISOString(),
      hmac_verified: true,
      anti_passback_status: "PASSED_FIRST_SCAN"
    },
    timestamp: new Date().toISOString()
  }, null, 2);

  // Update stat counter
  const checkinStat = document.getElementById('statCheckinCount');
  if (checkinStat) {
    const current = parseInt(checkinStat.textContent.replace(',', '')) || 1482;
    checkinStat.textContent = (current + 1).toLocaleString();
  }
}

// Handler 2: AI Writer 5W+1H
function handleGenerateArticle(event) {
  event.preventDefault();
  const topic = document.getElementById('aiTopic').value;
  const keyPoints = document.getElementById('aiKeyPoints').value;

  const output = document.getElementById('aiArticleOutput');
  output.style.display = 'block';
  output.textContent = "⏳ Memproses Satya Writer AI Engine (Pemotongan 500 Token)...";

  setTimeout(() => {
    output.textContent = JSON.stringify({
      code: "SUCCESS",
      message: "Artikel 5W+1H berhasil dihasilkan oleh Satya Writer AI",
      data: {
        title: topic,
        who: "Kepala Desa Sukamaju, Camat, dan 150 Keluarga Penerima Manfaat (KPM)",
        what: "Penyaluran Bantuan Langsung Tunai (BLT) Dana Desa Tahap I T.A 2026",
        where: "Balai Desa Sukamaju, Kecamatan Ciawi",
        when: new Date().toLocaleDateString('id-ID', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }),
        why: "Meningkatkan kesejahteraan sosial dan pemenuhan kebutuhan pokok warga desa kurang mampu",
        how: "Penyaluran dilakukan secara transparan melalui verifikasi barcode KTP elektronik warga",
        content_preview: `BALAI DESA SUKAMAJU — Pemerintah Desa Sukamaju telah sukses menyalurkan ${topic} pada hari ini. Kegiatan ini dihadiri langsung oleh Kepala Desa beserta unsur jajaran Muspika. Total bantuan senilai Rp 45.000.000 telah diserahkan secara transparan kepada 150 KPM yang terdata dalam SIPD.`,
        token_deducted: 500,
        remaining_quota: 57000
      },
      timestamp: new Date().toISOString()
    }, null, 2);
  }, 600);
}

// Handler 3: SEO Generator
function handleGenerateSEO(event) {
  event.preventDefault();
  const topic = document.getElementById('seoTopic').value;

  const output = document.getElementById('seoResultOutput');
  output.style.display = 'block';

  output.textContent = JSON.stringify({
    code: "SUCCESS",
    message: "Metadata SEO berhasil dihasilkan oleh Satya SEO AI Engine",
    data: {
      meta_title: `${topic} | Portal Resmi Desa Sukamaju`,
      meta_description: `Informasi lengkap mengenai ${topic}. Akses layanan publik terpadu, syarat dokumen, dan jadwal pelayanan online di Desa Sukamaju.`,
      keywords: ["Desa Sukamaju", "Administrasi Desa", "Layanan KTP KK", "SPBE Desa"],
      og_title: topic,
      og_description: `Panduan resmi pengurusan ${topic} online.`,
      og_type: "website"
    },
    timestamp: new Date().toISOString()
  }, null, 2);
}

// Handler 4: Stunting Risk Calculator
function handleCalculateStunting(event) {
  event.preventDefault();
  const nik = document.getElementById('posyanduNIK').value;
  const name = document.getElementById('posyanduName').value;
  const height = parseFloat(document.getElementById('posyanduHeight').value);
  const weight = parseFloat(document.getElementById('posyanduWeight').value);

  const output = document.getElementById('stuntingResultOutput');
  output.style.display = 'block';

  // Standard calculation approximation
  const medianHeight = 86.4;
  const stdDev = 3.5;
  const zScore = Math.round(((height - medianHeight) / stdDev) * 100) / 100;

  let stuntingStatus = "NORMAL";
  if (zScore < -3.0) stuntingStatus = "SEVERELY_STUNTED";
  else if (zScore < -2.0) stuntingStatus = "STUNTED";

  output.textContent = JSON.stringify({
    code: "SUCCESS",
    message: "Analisis risiko stunting WHO Z-Score berhasil diproses",
    data: {
      child_nik: nik,
      child_name: name,
      age_in_months: 24,
      measured_height_cm: height,
      measured_weight_kg: weight,
      z_score_height_for_age: zScore,
      stunting_status: stuntingStatus,
      nutrition_status: weight < 10 ? "MALNUTRITION" : "NORMAL",
      recommendation: stuntingStatus === "NORMAL" 
        ? "Pertahankan asupan gizi seimbang dan ikuti penimbangan bulanan di Posyandu."
        : "Diperlukan intervensi PMT (Pemberian Makanan Tambahan) dan rujukan Puskesmas."
    },
    timestamp: new Date().toISOString()
  }, null, 2);
}

// Handler 5: Village Asset Registration
function handleRecordAsset(event) {
  event.preventDefault();
  const name = document.getElementById('assetName').value;
  const code = document.getElementById('assetCode').value;
  const permendagri = document.getElementById('assetPermendagri').value;
  const cost = parseFloat(document.getElementById('assetCost').value);

  const output = document.getElementById('assetResultOutput');
  output.style.display = 'block';

  output.textContent = JSON.stringify({
    code: "SUCCESS",
    message: "Aset Desa Berhasil Terdaftar dalam SIMDES / SIPD",
    data: {
      asset_code: code,
      permendagri_code: permendagri,
      asset_name: name,
      category: "Peralatan & Mesin",
      acquisition_cost: cost,
      current_value: cost,
      condition: "GOOD",
      qr_code_signature: `HMAC_SHA256_AST_${Date.now()}_SECURE_SIG`,
      created_at: new Date().toISOString()
    },
    timestamp: new Date().toISOString()
  }, null, 2);
}
