<script>
  // here is where the javascript code goes
  // the rest is the html and css
  // i just copy this from my previous project, so will have to overwrite it
</script>

<div
  class="flex min-h-screen w-full flex-col items-center justify-center bg-stone-200 lg:flex-row"
>
  <div
    class="flex w-full flex-col items-center justify-center gap-0 md:w-auto md:flex-row md:gap-40"
  >
    <!-- Left Side -->
    <div
      class="flex h-full w-full flex-col items-center justify-center lg:w-2/3"
    >
      <div
        class="flex w-full flex-col items-center justify-center gap-5 md:max-w-lg md:gap-y-10 2xl:-mt-20 2xl:max-w-3xl"
      >
        <span
          class="flex gap-1 rounded-full border border-stone-300 px-3 py-1 text-sm text-stone-700 md:text-base"
        >
          Manage Your Projects And Be More Productive
        </span>
        <p
          class="flex flex-col gap-0 text-center text-4xl font-black text-blue-700 md:gap-4 md:text-6xl 2xl:text-7xl"
        >
          <span>TaskFlow</span>
        </p>
        <div class="cell">
          <div class="circle rotate-in-up-left"></div>
        </div>
      </div>
    </div>

    <!-- Right Side -->
    <div
      class="flex w-full flex-col items-center justify-center p-4 md:w-1/3 md:p-1"
    >
      <form>
        <div>
          <p class="text-center text-3xl font-bold text-blue-600">
            Welcome Back!
          </p>
        </div>
        <div class="flex flex-col gap-y-5">
          <div>
            <label>Email</label>
            <input
              color="blue"
              placeholder="email@example.com"
              type="email"
              name="email"
              class="w-full rounded-full"
            />
          </div>
          <div>
            <label>Password</label>
            <input
              color="blue"
              placeholder="********"
              type="password"
              name="password"
              class="w-full rounded-full"
            />
          </div>

          <span
            class="cursor-pointer text-sm text-stone-500 hover:text-blue-600 hover:underline"
          >
            Forget Password?
          </span>

          <button
            type="submit"
            color="blue"
            class="cursor-pointer text-stone-100"
          >
            Submit
          </button>
          <p class="mt-2 text-center text-sm text-blue-600">
            Or
            <a
              href="/signup"
              class="font-medium text-blue-600 transition duration-150 hover:text-blue-500"
            >
              create a new account
            </a>
          </p>
        </div>
      </form>
    </div>
  </div>
</div>
