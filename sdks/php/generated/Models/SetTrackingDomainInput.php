<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Set the Workspace's Tracking domain
*/
class SetTrackingDomainInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetTrackingDomainInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetTrackingDomainInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetTrackingDomainInput {
        return new SetTrackingDomainInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'host' => fn(ParseNode $n) => $o->setHost($n->getStringValue()),
        ];
    }

    /**
     * Gets the host property value. A host below a domain of your own, e.g. "t.example.com": never the apex (a CNAME cannot sitthere) nor one of the Instance's own hosts. Stored lower case, IDN as punycode.
     * @return string|null
    */
    public function getHost(): ?string {
        $val = $this->getBackingStore()->get('host');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'host'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('host', $this->getHost());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the host property value. A host below a domain of your own, e.g. "t.example.com": never the apex (a CNAME cannot sitthere) nor one of the Instance's own hosts. Stored lower case, IDN as punycode.
     * @param string|null $value Value to set for the host property.
    */
    public function setHost(?string $value): void {
        $this->getBackingStore()->set('host', $value);
    }

}
