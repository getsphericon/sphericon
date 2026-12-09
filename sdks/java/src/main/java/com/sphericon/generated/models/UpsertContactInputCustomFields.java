package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Typed custom field values keyed by the field&apos;s machine key, merged into the contact&apos;s. A newkey&apos;s first value sets the field&apos;s type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`&quot;42&quot;` for a number field, anyobject, list or null) fails the item, naming the field
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpsertContactInputCustomFields extends JsonObject implements Parsable {
    /**
     * Instantiates a new {@link UpsertContactInputCustomFields} and sets the default values.
     */
    public UpsertContactInputCustomFields() {
        super();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpsertContactInputCustomFields}
     */
    @jakarta.annotation.Nonnull
    public static UpsertContactInputCustomFields createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpsertContactInputCustomFields();
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(super.getFieldDeserializers());
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        super.serialize(writer);
    }
}
