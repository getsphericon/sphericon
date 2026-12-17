<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The sender settings of an SMTP, Mailgun or Postmark Connection.
*/
class ConnectedSmtpConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectedSmtpConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectedSmtpConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectedSmtpConfigInput {
        return new ConnectedSmtpConfigInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getConnectionId(): ?string {
        $val = $this->getBackingStore()->get('connectionId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectionId'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'connectionId' => fn(ParseNode $n) => $o->setConnectionId($n->getStringValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ConnectedSmtpConfigInput_kind::class)),
        ];
    }

    /**
     * Gets the from property value. The from property
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The fromName property
     * @return string|null
    */
    public function getFromName(): ?string {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return ConnectedSmtpConfigInput_kind|null
    */
    public function getKind(): ?ConnectedSmtpConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ConnectedSmtpConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('connectionId', $this->getConnectionId());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeStringValue('fromName', $this->getFromName());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the connectionId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the connectionId property.
    */
    public function setConnectionId(?string $value): void {
        $this->getBackingStore()->set('connectionId', $value);
    }

    /**
     * Sets the from property value. The from property
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The fromName property
     * @param string|null $value Value to set for the fromName property.
    */
    public function setFromName(?string $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param ConnectedSmtpConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?ConnectedSmtpConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
