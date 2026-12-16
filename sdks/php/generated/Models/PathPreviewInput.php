<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Choices for walking an Automation version for a Contact.
*/
class PathPreviewInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PathPreviewInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PathPreviewInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PathPreviewInput {
        return new PathPreviewInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the eventProperties property value. Sample Trigger Event properties, including the Enrollment key when configured.
     * @return JsonObject|null
    */
    public function getEventProperties(): ?JsonObject {
        $val = $this->getBackingStore()->get('eventProperties');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventProperties'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'eventProperties' => fn(ParseNode $n) => $o->setEventProperties($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'httpSamples' => fn(ParseNode $n) => $o->setHttpSamples($n->getObjectValue([PreviewHttpSamples::class, 'createFromDiscriminatorValue'])),
            'version' => fn(ParseNode $n) => $o->setVersion($n->getEnumValue(PathPreviewVersion::class)),
            'waitOutcomes' => fn(ParseNode $n) => $o->setWaitOutcomes($n->getObjectValue([PreviewWaitOutcomes::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the httpSamples property value. Sample 2xx JSON bodies by HTTP Step name.
     * @return PreviewHttpSamples|null
    */
    public function getHttpSamples(): ?PreviewHttpSamples {
        $val = $this->getBackingStore()->get('httpSamples');
        if (is_null($val) || $val instanceof PreviewHttpSamples) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpSamples'");
    }

    /**
     * Gets the version property value. The version property
     * @return PathPreviewVersion|null
    */
    public function getVersion(): ?PathPreviewVersion {
        $val = $this->getBackingStore()->get('version');
        if (is_null($val) || $val instanceof PathPreviewVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'version'");
    }

    /**
     * Gets the waitOutcomes property value. Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
     * @return PreviewWaitOutcomes|null
    */
    public function getWaitOutcomes(): ?PreviewWaitOutcomes {
        $val = $this->getBackingStore()->get('waitOutcomes');
        if (is_null($val) || $val instanceof PreviewWaitOutcomes) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitOutcomes'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeObjectValue('eventProperties', $this->getEventProperties());
        $writer->writeObjectValue('httpSamples', $this->getHttpSamples());
        $writer->writeEnumValue('version', $this->getVersion());
        $writer->writeObjectValue('waitOutcomes', $this->getWaitOutcomes());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the eventProperties property value. Sample Trigger Event properties, including the Enrollment key when configured.
     * @param JsonObject|null $value Value to set for the eventProperties property.
    */
    public function setEventProperties(?JsonObject $value): void {
        $this->getBackingStore()->set('eventProperties', $value);
    }

    /**
     * Sets the httpSamples property value. Sample 2xx JSON bodies by HTTP Step name.
     * @param PreviewHttpSamples|null $value Value to set for the httpSamples property.
    */
    public function setHttpSamples(?PreviewHttpSamples $value): void {
        $this->getBackingStore()->set('httpSamples', $value);
    }

    /**
     * Sets the version property value. The version property
     * @param PathPreviewVersion|null $value Value to set for the version property.
    */
    public function setVersion(?PathPreviewVersion $value): void {
        $this->getBackingStore()->set('version', $value);
    }

    /**
     * Sets the waitOutcomes property value. Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
     * @param PreviewWaitOutcomes|null $value Value to set for the waitOutcomes property.
    */
    public function setWaitOutcomes(?PreviewWaitOutcomes $value): void {
        $this->getBackingStore()->set('waitOutcomes', $value);
    }

}
