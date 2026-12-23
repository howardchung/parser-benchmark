use std::io::{self, BufRead, BufReader, Read};

use anyhow::Result;

const ZSTD_MAGIC: [u8; 4] = [0x28, 0xB5, 0x2F, 0xFD];
const BZIP2_MAGIC: [u8; 3] = [0x42, 0x5A, 0x68];

/// Sniffs Zstd, Bzip2, or raw .dem magic bytes and returns a streaming reader
/// yielding uncompressed Source 2 demo bytes.
pub fn wrap_decompression<R: Read + 'static>(reader: R) -> Result<Box<dyn Read>> {
    let mut br = BufReader::with_capacity(256 * 1024, reader);
    let peek = br.fill_buf()?;
    if peek.len() >= 4 && peek[..4] == ZSTD_MAGIC {
        let dec = zstd::stream::read::Decoder::new(br)?;
        Ok(Box::new(dec))
    } else if peek.len() >= 3 && peek[..3] == BZIP2_MAGIC {
        let dec = bzip2::read::BzDecoder::new(br);
        Ok(Box::new(dec))
    } else {
        Ok(Box::new(br))
    }
}

/// Reads and decompresses an entire replay stream into a Vec<u8> for zero-copy
/// `Parser::from_slice` parsing.
pub fn read_all_decompressed<R: Read + 'static>(reader: R) -> Result<Vec<u8>> {
    let mut dec = wrap_decompression(reader)?;
    let mut buf = Vec::with_capacity(32 * 1024 * 1024);
    io::copy(&mut dec, &mut buf)?;
    Ok(buf)
}
