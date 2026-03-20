/**
 * Inicia sesión de un usuario.
 * @param {string} email
 * @param {string} password
 */
async function login(email, password) {
    const response = await fetch('/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ email: email, password: password }),
    });

    const data = await response.json();

    if (!response.ok) {
        throw new Error(data.error || 'Credenciales incorrectas');
    }

    // Guardamos tokens y datos del usuario
    sessionStorage.setItem('access_token', data.access_token);
    sessionStorage.setItem('refresh_token', data.refresh_token);
    sessionStorage.setItem('user', JSON.stringify(data.user));

    return data;
}

/**
 * Registra un nuevo usuario.
 * @param {object} payload 
 */
async function register(payload) {
    const apiPayload = {
        user_name: payload.username,
        email: payload.email,
        password: payload.password,
        weight: parseFloat(payload.weight_kg),
        height: parseFloat(payload.height_cm),
        objetive: payload.goal,
        role: 'client' // Por defecto se registran como clientes
    };

    const response = await fetch('/register', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(apiPayload),
    });

    const data = await response.json();

    if (!response.ok) {
        throw new Error(data.error || 'Error al registrar usuario');
    }

    return data;
}