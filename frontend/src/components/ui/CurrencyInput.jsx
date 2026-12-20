import { formatNumberDots, parseDigits } from '../../utils/format';

export default function CurrencyInput({
  label,
  value,
  onChange,
  placeholder = '0',
  error,
  id,
  name,
  disabled = false,
}) {
  const displayValue = value === '' || value === null || value === undefined
    ? ''
    : formatNumberDots(value);

  const handleChange = (e) => {
    const raw = parseDigits(e.target.value);
    onChange(e.target.value.replace(/\D/g, '') === '' ? '' : raw);
  };

  return (
    <div>
      {label && (
        <label htmlFor={id} className="block text-sm font-semibold text-primary mb-2">
          {label}
        </label>
      )}
      <div
        className={`flex items-center w-full rounded-2xl bg-white border px-4 py-3.5 transition-colors focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary ${
          error ? 'border-red-400' : 'border-gray-200'
        }`}
      >
        <span className="text-gray-500 font-medium mr-1.5 select-none">Rp</span>
        <input
          id={id}
          name={name}
          type="text"
          inputMode="numeric"
          value={displayValue}
          onChange={handleChange}
          placeholder={placeholder}
          disabled={disabled}
          className="w-full bg-transparent text-gray-800 placeholder-gray-400 text-base outline-none"
        />
      </div>
      {error && <p className="text-xs text-red-500 mt-1.5">{error}</p>}
    </div>
  );
}
