package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console&apos;s Workspace settings.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WorkspaceResourcePostalAddress extends PostalAddress implements Parsable {
    /**
     * Instantiates a new {@link WorkspaceResourcePostalAddress} and sets the default values.
     */
    public WorkspaceResourcePostalAddress() {
        super();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WorkspaceResourcePostalAddress}
     */
    @jakarta.annotation.Nonnull
    public static WorkspaceResourcePostalAddress createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WorkspaceResourcePostalAddress();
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
