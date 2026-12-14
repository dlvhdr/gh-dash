export function GET() {
  return new Response(
    JSON.stringify({
      $schema: "https://json-schema.org/draft/2020-12/schema",
      $id: "pr.schema.json",
      title: "PR Section Layout",
      description: "Defines the columns a PR section displays in its table.",
      type: "object",
      default: {
        updatedAt: {
          width: 7,
        },
        repo: {
          width: 15,
        },
        author: {
          width: 15,
        },
        labels: {
          width: 22,
          hidden: true,
        },
        assignees: {
          width: 20,
          hidden: true,
        },
        base: {
          width: 15,
          hidden: true,
        },
        commits: {
          width: 5,
          hidden: true,
        },
        lines: {
          width: 16,
        },
      },
      properties: {
        updatedAt: {
          title: "PR Updated At Column",
          description:
            "Defines options for the updated at column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 7,
          },
        },
        state: {
          title: "PR State Column",
          description: "Defines options for the state column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
        },
        repo: {
          title: "PR Repo Column",
          description: "Defines options for the repo column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 15,
          },
        },
        title: {
          title: "PR Title Column",
          description: "Defines options for the title column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
        },
        author: {
          title: "PR Author Column",
          description: "Defines options for the author column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 15,
          },
        },
        authorIcon: {
          title: "PR Author Role Icon",
          description:
            "Defines options for the role icon for each PR in a PR section.",
          type: "object",
          properties: {
            hidden: {
              title: "Hide Author Role Icon",
              description:
                "Specify whether the role icon for PR authors should be hidden from view.",
              type: "boolean",
            },
          },
        },
        labels: {
          title: "PR Labels Column",
          description:
            "Defines options for the labels column in a PR section. Shows PR labels as colored pills.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 22,
            hidden: true,
          },
        },
        assignees: {
          title: "PR Assignees Column",
          description:
            "Defines options for the assignees column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 20,
            hidden: true,
          },
        },
        base: {
          title: "PR Base Column",
          description: "Defines options for the base column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 15,
            hidden: true,
          },
        },
        linkedIssues: {
          title: "PR Linked Issues Column",
          description:
            "Defines options for the linked issues column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 3,
          },
        },
        numComments: {
          title: "Number of Comments Column",
          description:
            "Defines options for the number of comments column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
        },
        reviewStatus: {
          title: "PR Review Status Column",
          description:
            "Defines options for the review status column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
        },
        ci: {
          title: "PR Continuous Integration Column",
          description: "Defines options for the ci column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
        },
        conflicts: {
          title: "PR Conflicts Column",
          description:
            "Defines options for the conflicts column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 3,
          },
        },
        commits: {
          title: "PR Commits Column",
          description:
            "Defines options for the commits column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 5,
            hidden: true,
          },
        },
        lines: {
          title: "PR Lines Column",
          description: "Defines options for the lines column in a PR section.",
          type: "object",
          oneOf: [
            {
              $ref: "./options.json",
            },
          ],
          default: {
            width: 16,
          },
        },
      },
    }),
  );
}
